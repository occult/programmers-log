package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/mdp/qrterminal/v3"
	"go.mau.fi/whatsmeow"
	waProto "go.mau.fi/whatsmeow/binary/proto"
	"go.mau.fi/whatsmeow/proto/waCompanionReg"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto"
)

type CollectedMessage struct {
	ChatJID    string    `json:"chat_jid"`
	SenderJID  string    `json:"sender_jid"`
	SenderName string    `json:"sender_name"`
	Timestamp  time.Time `json:"timestamp"`
	Type       string    `json:"type"`
	Text       string    `json:"text"`
}

type collector struct {
	mu           sync.Mutex
	messages     map[string][]CollectedMessage
	chatNames    map[string]string
	lastSync     time.Time
	syncCount    int
	loggedInAt   time.Time
	client       *whatsmeow.Client
	targetSubstr []string
}

func newCollector() *collector {
	return &collector{
		messages:     make(map[string][]CollectedMessage),
		chatNames:    make(map[string]string),
		targetSubstr: []string{"programmers", "programadores"},
	}
}

func extractText(msg *waProto.Message) (string, string) {
	if msg == nil {
		return "", ""
	}
	if t := msg.GetConversation(); t != "" {
		return "text", t
	}
	if et := msg.GetExtendedTextMessage(); et != nil && et.GetText() != "" {
		return "text", et.GetText()
	}
	if im := msg.GetImageMessage(); im != nil {
		return "image", im.GetCaption()
	}
	if vm := msg.GetVideoMessage(); vm != nil {
		return "video", vm.GetCaption()
	}
	if dm := msg.GetDocumentMessage(); dm != nil {
		return "document", dm.GetTitle()
	}
	if am := msg.GetAudioMessage(); am != nil {
		return "audio", ""
	}
	if sm := msg.GetStickerMessage(); sm != nil {
		return "sticker", ""
	}
	if pm := msg.GetPollCreationMessageV3(); pm != nil {
		return "poll", pm.GetName()
	}
	if pm := msg.GetPollCreationMessage(); pm != nil {
		return "poll", pm.GetName()
	}
	if rm := msg.GetReactionMessage(); rm != nil {
		return "reaction", rm.GetText()
	}
	if em := msg.GetEphemeralMessage(); em != nil {
		return extractText(em.GetMessage())
	}
	if vo := msg.GetViewOnceMessage(); vo != nil {
		return extractText(vo.GetMessage())
	}
	if dsm := msg.GetDeviceSentMessage(); dsm != nil {
		return extractText(dsm.GetMessage())
	}
	return "other", ""
}

func (c *collector) add(chatJID string, m CollectedMessage) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.messages[chatJID] = append(c.messages[chatJID], m)
}

func (c *collector) handleHistorySync(evt *events.HistorySync) {
	c.mu.Lock()
	c.lastSync = time.Now()
	c.syncCount++
	n := c.syncCount
	c.mu.Unlock()

	total := 0
	for _, conv := range evt.Data.GetConversations() {
		chatJID, err := types.ParseJID(conv.GetID())
		if err != nil {
			continue
		}
		if chatJID.Server != types.GroupServer {
			continue
		}
		if name := conv.GetName(); name != "" {
			c.mu.Lock()
			c.chatNames[chatJID.String()] = name
			c.mu.Unlock()
		}
		for _, histMsg := range conv.GetMessages() {
			parsed, err := c.client.ParseWebMessage(chatJID, histMsg.GetMessage())
			if err != nil {
				continue
			}
			msgType, text := extractText(parsed.Message)
			if msgType == "other" && text == "" {
				continue
			}
			c.add(chatJID.String(), CollectedMessage{
				ChatJID:    chatJID.String(),
				SenderJID:  parsed.Info.Sender.ToNonAD().String(),
				SenderName: parsed.Info.PushName,
				Timestamp:  parsed.Info.Timestamp,
				Type:       msgType,
				Text:       text,
			})
			total++
		}
	}
	fmt.Printf("[coleta] Lote de histórico #%d recebido (%d mensagens de grupos até agora neste lote)\n", n, total)
}

func (c *collector) handleLiveMessage(evt *events.Message) {
	if evt.Info.Chat.Server != types.GroupServer {
		return
	}
	msgType, text := extractText(evt.Message)
	if msgType == "other" && text == "" {
		return
	}
	c.add(evt.Info.Chat.String(), CollectedMessage{
		ChatJID:    evt.Info.Chat.String(),
		SenderJID:  evt.Info.Sender.ToNonAD().String(),
		SenderName: evt.Info.PushName,
		Timestamp:  evt.Info.Timestamp,
		Type:       msgType,
		Text:       text,
	})
}

func (c *collector) refreshGroupNames(ctx context.Context) {
	groups, err := c.client.GetJoinedGroups(ctx)
	if err != nil {
		fmt.Printf("[aviso] Não consegui listar os grupos: %v\n", err)
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, g := range groups {
		c.chatNames[g.JID.String()] = g.Name
	}
	fmt.Printf("[coleta] %d grupos encontrados na conta\n", len(groups))
}

func (c *collector) findTarget() (string, string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for jid, name := range c.chatNames {
		lower := strings.ToLower(name)
		for _, sub := range c.targetSubstr {
			if strings.Contains(lower, sub) {
				return jid, name
			}
		}
	}
	return "", ""
}

func (c *collector) dump() {
	c.mu.Lock()
	defer c.mu.Unlock()

	type groupSummary struct {
		JID      string `json:"jid"`
		Name     string `json:"name"`
		Messages int    `json:"messages"`
	}
	var summary []groupSummary
	for jid, msgs := range c.messages {
		summary = append(summary, groupSummary{JID: jid, Name: c.chatNames[jid], Messages: len(msgs)})
	}
	for jid, name := range c.chatNames {
		if _, ok := c.messages[jid]; !ok {
			summary = append(summary, groupSummary{JID: jid, Name: name, Messages: 0})
		}
	}
	sort.Slice(summary, func(i, j int) bool { return summary[i].Messages > summary[j].Messages })
	if data, err := json.MarshalIndent(summary, "", "  "); err == nil {
		os.WriteFile("groups_summary.json", data, 0644)
	}

	var targetJID, targetName string
	for jid, name := range c.chatNames {
		lower := strings.ToLower(name)
		for _, sub := range c.targetSubstr {
			if strings.Contains(lower, sub) {
				targetJID, targetName = jid, name
			}
		}
	}

	if targetJID == "" {
		fmt.Println("\n[atenção] Não encontrei nenhum grupo com nome parecido com \"Programmers\".")
		fmt.Println("Veja groups_summary.json com a lista de grupos e quantidades de mensagens coletadas.")
		return
	}

	msgs := c.messages[targetJID]
	sort.Slice(msgs, func(i, j int) bool { return msgs[i].Timestamp.Before(msgs[j].Timestamp) })

	if data, err := json.MarshalIndent(msgs, "", "  "); err == nil {
		os.WriteFile("programmers_messages.json", data, 0644)
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Grupo: %s (%s)\nMensagens coletadas: %d\n\n", targetName, targetJID, len(msgs)))
	for _, m := range msgs {
		name := m.SenderName
		if name == "" {
			name = m.SenderJID
		}
		line := m.Text
		if m.Type != "text" {
			if line != "" {
				line = fmt.Sprintf("[%s] %s", m.Type, line)
			} else {
				line = fmt.Sprintf("[%s]", m.Type)
			}
		}
		sb.WriteString(fmt.Sprintf("[%s] %s: %s\n", m.Timestamp.Format("2006-01-02 15:04"), name, line))
	}
	os.WriteFile("programmers_messages.txt", []byte(sb.String()), 0644)

	fmt.Printf("\n✅ Grupo encontrado: %q — %d mensagens salvas em:\n", targetName, len(msgs))
	fmt.Println("   - programmers_messages.json")
	fmt.Println("   - programmers_messages.txt")
	fmt.Println("   - groups_summary.json (todos os grupos)")
}

func main() {
	ctx := context.Background()
	store.DeviceProps.RequireFullSync = proto.Bool(true)
	store.DeviceProps.HistorySyncConfig = &waCompanionReg.DeviceProps_HistorySyncConfig{
		FullSyncDaysLimit:   proto.Uint32(365),
		FullSyncSizeMbLimit: proto.Uint32(5000),
		StorageQuotaMb:      proto.Uint32(5000),
	}
	dbLog := waLog.Stdout("Database", "ERROR", true)
	container, err := sqlstore.New(ctx, "sqlite3", "file:whatsapp-session.db?_foreign_keys=on", dbLog)
	if err != nil {
		fmt.Println("Erro ao abrir banco de sessão:", err)
		os.Exit(1)
	}
	deviceStore, err := container.GetFirstDevice(ctx)
	if err != nil {
		fmt.Println("Erro ao carregar dispositivo:", err)
		os.Exit(1)
	}

	client := whatsmeow.NewClient(deviceStore, waLog.Stdout("Client", "ERROR", true))
	c := newCollector()
	c.client = client

	loggedIn := make(chan struct{}, 1)

	client.AddEventHandler(func(evt interface{}) {
		switch v := evt.(type) {
		case *events.HistorySync:
			c.handleHistorySync(v)
		case *events.Message:
			c.handleLiveMessage(v)
		case *events.Connected:
			select {
			case loggedIn <- struct{}{}:
			default:
			}
		}
	})

	if client.Store.ID == nil {
		qrChan, _ := client.GetQRChannel(ctx)
		if err := client.Connect(); err != nil {
			fmt.Println("Erro ao conectar:", err)
			os.Exit(1)
		}
		fmt.Println("\n📱 Abra o WhatsApp no celular → Configurações → Dispositivos conectados → Conectar dispositivo, e escaneie o QR code abaixo:")
		go func() {
			for evt := range qrChan {
				if evt.Event == "code" {
					fmt.Println()
					qrterminal.GenerateHalfBlock(evt.Code, qrterminal.L, os.Stdout)
					fmt.Println("\n(Se expirar, um novo QR code aparece automaticamente.)")
				} else {
					fmt.Println("[login]", evt.Event)
				}
			}
		}()
	} else {
		fmt.Println("Sessão existente encontrada, reconectando (sem QR code)...")
		if err := client.Connect(); err != nil {
			fmt.Println("Erro ao conectar:", err)
			os.Exit(1)
		}
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	finish := func() {
		c.refreshGroupNames(ctx)
		c.dump()
		client.Disconnect()
	}

	select {
	case <-loggedIn:
		fmt.Println("\n✅ Conectado! Recebendo histórico de mensagens do WhatsApp...")
		fmt.Println("   Isso pode levar 1–3 minutos. O programa encerra sozinho quando terminar.")
	case <-sigCh:
		fmt.Println("\nInterrompido antes do login.")
		client.Disconnect()
		return
	}

	c.mu.Lock()
	c.loggedInAt = time.Now()
	c.mu.Unlock()

	go func() {
		time.Sleep(8 * time.Second)
		c.refreshGroupNames(ctx)
	}()

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-sigCh:
			fmt.Println("\nEncerrando e salvando o que foi coletado...")
			finish()
			return
		case <-ticker.C:
			c.mu.Lock()
			gotSync := c.syncCount > 0
			quietFor := time.Since(c.lastSync)
			waitedFor := time.Since(c.loggedInAt)
			c.mu.Unlock()
			if gotSync && quietFor > 2*time.Minute {
				fmt.Println("\nHistórico completo recebido. Salvando...")
				finish()
				return
			}
			if !gotSync && waitedFor > 6*time.Minute {
				fmt.Println("\nNenhum histórico recebido em 6 minutos. Salvando o que houver...")
				finish()
				return
			}
		}
	}
}
