package hostidentity

import (
	"encoding/binary"
	"testing"
	"time"
)

func TestNoncesStayBounded(t *testing.T) {
	n := newNonces(time.Minute, 100)
	now := time.Now()
	evictions := 0
	for i := range 10_000 {
		var nonce [16]byte
		binary.BigEndian.PutUint64(nonce[:], uint64(i))
		isNew, evicted := n.add("t", [32]byte{}, nonce, now)
		if !isNew {
			t.Fatalf("nonce %d reported as seen", i)
		}
		if evicted {
			evictions++
		}
		if again, _ := n.add("t", [32]byte{}, nonce, now); again {
			t.Fatalf("nonce %d forgotten at once", i)
		}
		if n.len() > 100 {
			t.Fatalf("%d entries held", n.len())
		}
	}
	if evictions == 0 {
		t.Fatal("dropping entries early was not reported")
	}
	if other, _ := n.add("t2", [32]byte{}, [16]byte{}, now); !other {
		t.Fatal("two organizations share nonces")
	}
}
