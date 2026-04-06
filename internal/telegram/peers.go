package telegram

import (
	"sync"

	"github.com/gotd/td/tg"
)

// peerCache stores resolved InputPeer objects with access hashes.
type peerCache struct {
	mu    sync.RWMutex
	peers map[int64]tg.InputPeerClass
}

func newPeerCache() *peerCache {
	return &peerCache{
		peers: make(map[int64]tg.InputPeerClass),
	}
}

// Store adds or updates a peer in the cache.
func (c *peerCache) Store(id int64, peer tg.InputPeerClass) {
	c.mu.Lock()
	c.peers[id] = peer
	c.mu.Unlock()
}

// Load returns a cached peer if available.
func (c *peerCache) Load(id int64) (tg.InputPeerClass, bool) {
	c.mu.RLock()
	peer, ok := c.peers[id]
	c.mu.RUnlock()
	return peer, ok
}

// StoreFromEntities extracts and caches peers from dialog/message response entities.
func (c *peerCache) StoreFromEntities(users []tg.UserClass, chats []tg.ChatClass) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, u := range users {
		if user, ok := u.(*tg.User); ok && user.AccessHash != 0 {
			c.peers[user.ID] = &tg.InputPeerUser{
				UserID:     user.ID,
				AccessHash: user.AccessHash,
			}
		}
	}

	for _, ch := range chats {
		switch v := ch.(type) {
		case *tg.Chat:
			c.peers[v.ID] = &tg.InputPeerChat{ChatID: v.ID}
		case *tg.Channel:
			if v.AccessHash != 0 {
				c.peers[v.ID] = &tg.InputPeerChannel{
					ChannelID:  v.ID,
					AccessHash: v.AccessHash,
				}
			}
		}
	}
}
