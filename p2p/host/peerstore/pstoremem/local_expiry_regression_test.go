package pstoremem

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/core/peerstore"
	ma "github.com/multiformats/go-multiaddr"
)

type regressionClock struct{ seconds atomic.Int64 }

func (c *regressionClock) Now() time.Time { return time.Unix(c.seconds.Load(), 0) }

func TestLocalExpiryLifecycle(t *testing.T) {
	c := new(regressionClock)
	b := NewAddrBook(WithClock(c))
	defer b.Close()
	addr := ma.StringCast("/ip4/127.0.0.1/tcp/1")
	const lifetime = time.Second * 10
	a := peer.ID("control")
	z := peer.ID("subject")
	b.SetAddr(a, addr, lifetime)
	b.SetAddr(z, addr, peerstore.ConnectedAddrTTL)
	b.UpdateAddrs(z, peerstore.ConnectedAddrTTL, lifetime)
	c.seconds.Store(11)
	b.gc() // The in-memory address-book cleanup; not runtime.GC.
	if len(b.Addrs(a)) != 0 || len(b.Addrs(z)) != 0 {
		t.Fatal("expired address still visible")
	}
	if len(b.PeersWithAddrs()) != 0 {
		t.Error("expired backing entry remains after cleanup")
	}
	b.ClearAddrs(a)
	b.ClearAddrs(z)

	b.SetAddr(z, addr, peerstore.ConnectedAddrTTL)
	b.UpdateAddrs(z, peerstore.ConnectedAddrTTL, lifetime)
	b.SetAddr(z, addr, lifetime) // same TTL renewal may not duplicate the entry.
	b.UpdateAddrs(z, lifetime, peerstore.ConnectedAddrTTL)
	c.seconds.Store(22)
	b.gc()
	if len(b.Addrs(z)) != 1 || len(b.PeersWithAddrs()) != 1 {
		t.Fatal("connected address removed")
	}
	b.UpdateAddrs(z, peerstore.ConnectedAddrTTL, lifetime)
	c.seconds.Store(27)
	b.SetAddr(z, addr, lifetime)
	c.seconds.Store(33)
	b.gc()
	if len(b.Addrs(z)) != 1 || len(b.PeersWithAddrs()) != 1 {
		t.Fatal("renewed address prematurely removed")
	}
	c.seconds.Store(38)
	b.gc()
	if len(b.PeersWithAddrs()) != 0 {
		t.Error("renewed backing entry remains after cleanup")
	}

	b.SetAddr(z, addr, peerstore.ConnectedAddrTTL)
	b.UpdateAddrs(z, peerstore.ConnectedAddrTTL, lifetime)
	b.ClearAddrs(z)
	c.seconds.Store(49)
	b.gc()
	if len(b.PeersWithAddrs()) != 0 {
		t.Fatal("explicit clear left backing entry")
	}
	if len(b.addrs.expiringHeap) != 0 {
		t.Fatal("expiration queue retains records after clear")
	}
}
