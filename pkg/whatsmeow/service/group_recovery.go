package whatsmeow_service

import (
	"context"
	"sync"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/reflect/protoreflect"
)

const (
	groupMaxAge       = 14 * 24 * time.Hour
	groupRetryDelay   = 5 * time.Second
	groupResponseWait = 30 * time.Second
	groupRetention    = 5 * time.Minute
	groupMaxActive    = 8
	groupMaxTracked   = 128
)

type groupMessageKey struct {
	chat types.JID
	id   types.MessageID
}

type groupAttempt struct {
	sender, alt types.JID
	expires     time.Time
	requestID   types.MessageID
	done        chan struct{}
}

// Limit server-requested resends of outgoing messages. Incoming group
// recovery below is independent and never enables blanket phone requests.
func allowMessageRetry(_ *events.Receipt, _ types.MessageID, count int, _ *waE2E.Message) bool {
	return count >= 0 && count < 5
}

// One tracker per connected client, shared by its settings snapshots. Retain
// only routing metadata, never ciphertext, plaintext or key material.
type groupRecovery struct {
	owner    *MyClient
	mu       sync.Mutex
	active   int
	attempts map[groupMessageKey]*groupAttempt
	send     func(context.Context, types.JID, *waE2E.Message, ...whatsmeow.SendRequestExtra) (whatsmeow.SendResponse, error)
}

func newGroupRecovery(m *MyClient) *groupRecovery {
	return &groupRecovery{owner: m, attempts: make(map[groupMessageKey]*groupAttempt), send: m.WAClient.SendMessage}
}

func (g *groupRecovery) ignored() bool {
	m := g.owner
	if m.settingsMu != nil {
		m.settingsMu.RLock()
		defer m.settingsMu.RUnlock()
	}
	return m.Instance == nil || m.Instance.IgnoreGroups || m.config.EventIgnoreGroup
}

func (g *groupRecovery) schedule(evt *events.UndecryptableMessage) {
	m := g.owner
	log := m.loggerWrapper.GetLogger(m.userID)
	info := evt.Info
	if g.ignored() {
		log.LogDebug("[%s] Group recovery skipped reason=ignored_group", m.userID)
		return
	}
	if evt.IsUnavailable || (!info.Timestamp.IsZero() && time.Since(info.Timestamp) > groupMaxAge) ||
		!info.IsGroup || info.Chat.User == "" || info.Chat.Server != types.GroupServer || info.IsFromMe || info.ID == "" || len(info.ID) > 128 ||
		info.Sender.User == "" || (info.Sender.Server != types.HiddenUserServer && info.Sender.Server != types.DefaultUserServer) ||
		info.Edit != "" || info.StanzaTag != "message" || evt.DecryptFailMode != events.DecryptFailShow || evt.UnavailableType != events.UnavailableTypeUnknown {
		log.LogWarn("[%s] Group sender key unavailable, native retry only", m.userID)
		return
	}
	key := groupMessageKey{info.Chat, info.ID}
	now := time.Now()
	g.mu.Lock()
	for k, v := range g.attempts {
		if !now.Before(v.expires) {
			delete(g.attempts, k)
		}
	}
	if g.attempts[key] != nil {
		g.mu.Unlock()
		return
	}
	if g.active >= groupMaxActive || len(g.attempts) >= groupMaxTracked {
		g.mu.Unlock()
		log.LogWarn("[%s] Group recovery limit reached, native retry only", m.userID)
		return
	}
	attempt := &groupAttempt{sender: info.Sender.ToNonAD(), alt: info.SenderAlt.ToNonAD(), expires: now.Add(groupRetention), done: make(chan struct{})}
	g.attempts[key] = attempt
	g.active++
	g.mu.Unlock()
	log.LogDebug("[%s] Group recovery waiting for sender retry", m.userID)
	sender := info.Sender
	m.async(func() { g.wait(key, sender, attempt) })
}

func (g *groupRecovery) wait(key groupMessageKey, sender types.JID, a *groupAttempt) {
	defer func() { g.mu.Lock(); g.active--; g.mu.Unlock() }()
	m := g.owner
	ctx := m.runtimeContext()
	select {
	case <-ctx.Done():
		return
	case <-a.done:
		return
	case <-time.After(groupRetryDelay):
	}
	if !m.run.current() || g.ignored() {
		return
	}
	log := m.loggerWrapper.GetLogger(m.userID)
	client := m.WAClient
	own := client.Store.GetJID().ToNonAD()
	if own.IsEmpty() || own.Server != types.DefaultUserServer {
		log.LogWarn("[%s] Group recovery unavailable, no primary device", m.userID)
		return
	}
	// Use a peer protocol request to our own phone. Reserve the ID before
	// sending since a reply can race with the transport acknowledgement.
	id := client.GenerateMessageID()
	g.mu.Lock()
	if g.attempts[key] != a || isGroupDone(a) {
		g.mu.Unlock()
		return
	}
	a.requestID = id
	g.mu.Unlock()
	reqCtx, cancel := context.WithTimeout(ctx, groupResponseWait)
	defer cancel()
	request := client.BuildUnavailableMessageRequest(key.chat, sender, key.id)
	_, err := g.send(reqCtx, own, request, whatsmeow.SendRequestExtra{Peer: true, ID: id, Timeout: 10 * time.Second})
	if ctx.Err() != nil || isGroupDone(a) {
		return
	}
	if err != nil {
		log.LogWarn("[%s] Group recovery request failed (%T)", m.userID, err)
		return
	}
	select {
	case <-a.done:
		return
	case <-reqCtx.Done():
		if ctx.Err() == nil && !isGroupDone(a) {
			log.LogWarn("[%s] Group recovery timed out waiting for a readable copy", m.userID)
		}
	}
}

func isGroupDone(a *groupAttempt) bool {
	select {
	case <-a.done:
		return true
	default:
		return false
	}
}

// A standalone key distribution can share the ID with the following group
// ciphertext. It is not a recovered user message.
func onlyDistribution(msg *waE2E.Message) bool {
	if msg.GetSenderKeyDistributionMessage() == nil {
		return false
	}
	only := true
	msg.ProtoReflect().Range(func(f protoreflect.FieldDescriptor, _ protoreflect.Value) bool {
		switch f.Name() {
		case "senderKeyDistributionMessage", "messageContextInfo":
		default:
			only = false
		}
		return only
	})
	return only
}

func (g *groupRecovery) ownsRequest(id types.MessageID) bool {
	if id == "" {
		return false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, a := range g.attempts {
		if a.requestID == id {
			return true
		}
	}
	return false
}

func (g *groupRecovery) accept(evt *events.Message) bool {
	// WhatsMeow already dispatched the decoded copies from this control envelope.
	if resp := evt.Message.GetProtocolMessage().GetPeerDataOperationRequestResponseMessage(); resp != nil && evt.Info.IsFromMe && resp.GetPeerDataOperationRequestType() == waE2E.PeerDataOperationRequestType_PLACEHOLDER_MESSAGE_RESEND {
		return !g.ownsRequest(resp.GetStanzaID())
	}
	info := evt.Info
	phone := evt.UnavailableRequestID != ""
	if info.Chat.Server != types.GroupServer {
		return !phone || !g.ownsRequest(evt.UnavailableRequestID)
	}
	if info.IsFromMe || info.Edit != "" || evt.IsEdit {
		return !phone
	}
	key := groupMessageKey{info.Chat, info.ID}
	g.mu.Lock()
	a := g.attempts[key]
	if a == nil || !time.Now().Before(a.expires) {
		g.mu.Unlock()
		return !phone
	}
	sender, alt := info.Sender.ToNonAD(), info.SenderAlt.ToNonAD()
	matches := !sender.IsEmpty() && (sender == a.sender || sender == a.alt || !alt.IsEmpty() && (alt == a.sender || alt == a.alt))
	if !matches || phone && a.requestID != evt.UnavailableRequestID {
		g.mu.Unlock()
		return !phone
	}
	if evt.Message == nil || onlyDistribution(evt.Message) || isGroupDone(a) || phone && (evt.IsViewOnce || evt.IsViewOnceV2 || evt.IsViewOnceV2Extension) {
		g.mu.Unlock()
		return false
	}
	close(a.done)
	g.mu.Unlock()
	if g.ignored() {
		return false
	}
	source := "sender"
	if phone {
		source = "primary_device"
	}
	m := g.owner
	m.loggerWrapper.GetLogger(m.userID).LogInfo("[%s] Group message recovered source=%s", m.userID, source)
	return true
}
