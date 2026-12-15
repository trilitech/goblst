package goblst_test

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
	blst "github.com/trilitech/goblst"
	"github.com/trilitech/goblst/minpk"
)

var sink [][]byte

// TestPairingTagAfterGC checks that a pairing context does not depend on the
// caller keeping its copy of the domain separation tag: the caller's slice is
// dropped and the heap is reused before the context hashes a message.
func TestPairingTagAfterGC(t *testing.T) {
	priv, err := minpk.GenerateKeyFrom(make([]byte, 32))
	require.NoError(t, err)
	pub := (*blst.P1Affine)(priv.PublicKey())
	msg := []byte("message")
	gtsig := blst.AggregatedInG2((*blst.P2Affine)(minpk.Sign(priv, msg, blst.Basic)))

	const iterations = 200
	for i := range iterations {
		tag := blst.Basic.Tag(2)
		p := blst.NewPairing(true, tag)
		tagLen := len(tag)
		tag = nil
		runtime.GC()
		for range 1000 {
			b := make([]byte, tagLen)
			for k := range b {
				b[k] = 0xa5
			}
			sink = append(sink, b)
		}
		sink = sink[:0]

		require.NoError(t, p.AggregateInG1(pub, true, nil, false, msg, nil))
		p.Commit()
		require.True(t, p.FinalVerify(gtsig), "iteration %d", i)
	}
}
