package bot

import (
	"context"
	"time"
)

// Visitors share the admin chat's send budget, and a Telegram 429 stalls the
// sequential update loop for everyone, so each visitor gets a small allowance.
const (
	floodWindow           = time.Minute
	floodLimit            = 20 // fits a full 10-item album with room to spare
	blockedNoticeCooldown = 10 * time.Minute
)

type visitorState struct {
	windowStart time.Time
	count       int
	warnedAt    time.Time
	blockedAt   time.Time
	admitted    int64 // last admitted update, so a retried delivery is not counted twice
}

// floodGuard is in-memory and resets on restart. The update loop is
// sequential, so it needs no locking.
type floodGuard struct {
	visitors  map[int64]*visitorState
	lastPrune time.Time
}

func (g *floodGuard) state(id int64, now time.Time) *visitorState {
	if g.visitors == nil {
		g.visitors = make(map[int64]*visitorState)
	}
	if now.Sub(g.lastPrune) >= floodWindow {
		for key, v := range g.visitors {
			if now.Sub(v.windowStart) >= floodWindow && now.Sub(v.warnedAt) >= floodWindow &&
				now.Sub(v.blockedAt) >= blockedNoticeCooldown {
				delete(g.visitors, key)
			}
		}
		g.lastPrune = now
	}
	v := g.visitors[id]
	if v == nil {
		v = &visitorState{}
		g.visitors[id] = v
	}
	return v
}

// allow counts one update from a visitor. The update loop retries a failed
// update with the same ID, and that retry keeps its admission instead of being
// counted again. When the allowance is exceeded it reports whether this is the
// first rejection of the window, so the visitor is told once instead of on
// every message.
func (g *floodGuard) allow(id, updateID int64, now time.Time) (allowed, warn bool) {
	v := g.state(id, now)
	if updateID > 0 && updateID == v.admitted {
		return true, false
	}
	if now.Sub(v.windowStart) >= floodWindow {
		v.windowStart, v.count = now, 0
	}
	v.count++
	if v.count <= floodLimit {
		if updateID > 0 {
			v.admitted = updateID
		}
		return true, false
	}
	if now.Sub(v.warnedAt) < floodWindow {
		return false, false
	}
	v.warnedAt = now
	return false, true
}

func (g *floodGuard) blockedNotice(id int64, now time.Time) bool {
	v := g.state(id, now)
	if !v.blockedAt.IsZero() && now.Sub(v.blockedAt) < blockedNoticeCooldown {
		return false
	}
	v.blockedAt = now
	return true
}

func (b *Bot) clock() time.Time {
	if b.now != nil {
		return b.now()
	}
	return time.Now()
}

// limitVisitor drops updates beyond a visitor's allowance. Banned visitors are
// dropped silently; their ban notice has its own cooldown.
func (b *Bot) limitVisitor(ctx context.Context, userID, chatID, updateID int64, locale string) bool {
	allowed, warn := b.flood.allow(userID, updateID, b.clock())
	if !allowed && warn && !b.store.Preference(userID).Blocked {
		b.notify(ctx, chatID, b.visitorLang(locale).Visitor.RateLimited)
	}
	return allowed
}

// blockedAlert tells a banned visitor about the ban at most once per cooldown.
// A failed notice is only logged so it cannot stall the update loop.
func (b *Bot) blockedAlert(ctx context.Context, userID, chatID int64, locale string) {
	if b.flood.blockedNotice(userID, b.clock()) {
		b.notify(ctx, chatID, b.visitorLang(locale).Visitor.Banned)
	}
}
