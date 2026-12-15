package goblst_test

import (
	"encoding/hex"
	"encoding/json"
	"math/big"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	blst "github.com/trilitech/goblst"
	"github.com/trilitech/goblst/minpk"
	"github.com/trilitech/goblst/minsig"
)

// TestNewPairingEmptyTag checks only that an empty tag does not panic. An
// empty tag is not standard (RFC 9380, section 3.1); see NewPairing.
func TestNewPairingEmptyTag(t *testing.T) {
	require.NotPanics(t, func() { blst.NewPairing(true, nil) })
	require.NotPanics(t, func() { blst.NewPairing(true, []byte{}) })
}

// TestHashEmptyInputs checks only that empty inputs do not panic. An empty
// suite is not standard (RFC 9380, section 3.1); see HashToP1.
func TestHashEmptyInputs(t *testing.T) {
	require.NotPanics(t, func() { blst.HashToP1(nil, nil, nil) })
	require.NotPanics(t, func() { blst.EncodeToP1(nil, nil, nil) })
	require.NotPanics(t, func() { blst.HashToP2(nil, nil, nil) })
	require.NotPanics(t, func() { blst.EncodeToP2(nil, nil, nil) })
}

type htcVectors struct {
	DST          string `json:"dst"`
	RandomOracle bool   `json:"randomOracle"`
	Vectors      []struct {
		Msg string `json:"msg"`
		P   struct {
			X string `json:"x"`
			Y string `json:"y"`
		} `json:"P"`
	} `json:"vectors"`
}

var fieldP, _ = new(big.Int).SetString("1a0111ea397fe69a4b1ba7b6434bacd764774b84f38512bf6730d2a0f6b0f6241eabfffeb153ffffb9feffffffffaaab", 16)

func readHTC(t *testing.T, name string) *htcVectors {
	t.Helper()
	data, err := os.ReadFile("blst/bindings/vectors/hash_to_curve/" + name)
	require.NoError(t, err)
	var v htcVectors
	require.NoError(t, json.Unmarshal(data, &v))
	return &v
}

func decodeFp(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(strings.TrimPrefix(s, "0x"))
	require.NoError(t, err)
	require.Len(t, b, 48)
	return b
}

// isLarger reports whether y > (p-1)/2, the sign convention of the
// compressed point encoding.
func isLarger(y []byte) bool {
	half := new(big.Int).Rsh(fieldP, 1)
	return new(big.Int).SetBytes(y).Cmp(half) > 0
}

func compressedG1(t *testing.T, x, y string) []byte {
	out := decodeFp(t, x)
	out[0] |= 0x80
	if isLarger(decodeFp(t, y)) {
		out[0] |= 0x20
	}
	return out
}

func compressedG2(t *testing.T, x, y string) []byte {
	xs := strings.Split(x, ",")
	ys := strings.Split(y, ",")
	out := append(decodeFp(t, xs[1]), decodeFp(t, xs[0])...)
	out[0] |= 0x80
	y0, y1 := decodeFp(t, ys[0]), decodeFp(t, ys[1])
	sign := isLarger(y1)
	if new(big.Int).SetBytes(y1).Sign() == 0 {
		sign = isLarger(y0)
	}
	if sign {
		out[0] |= 0x20
	}
	return out
}

// TestHashToCurveVectors runs the hash_to_curve vectors bundled with BLST,
// which include an empty message.
func TestHashToCurveVectors(t *testing.T) {
	for _, name := range []string{"BLS12381G1_XMD_SHA-256_SSWU_RO_.json", "BLS12381G1_XMD_SHA-256_SSWU_NU_.json"} {
		v := readHTC(t, name)
		for _, tc := range v.Vectors {
			var p *blst.P1
			if v.RandomOracle {
				p = blst.HashToP1([]byte(tc.Msg), []byte(v.DST), nil)
			} else {
				p = blst.EncodeToP1([]byte(tc.Msg), []byte(v.DST), nil)
			}
			require.Equal(t, compressedG1(t, tc.P.X, tc.P.Y), p.Compress(), "%s msg %q", name, tc.Msg)
		}
	}
	for _, name := range []string{"BLS12381G2_XMD_SHA-256_SSWU_RO_.json", "BLS12381G2_XMD_SHA-256_SSWU_NU_.json"} {
		v := readHTC(t, name)
		for _, tc := range v.Vectors {
			var p *blst.P2
			if v.RandomOracle {
				p = blst.HashToP2([]byte(tc.Msg), []byte(v.DST), nil)
			} else {
				p = blst.EncodeToP2([]byte(tc.Msg), []byte(v.DST), nil)
			}
			require.Equal(t, compressedG2(t, tc.P.X, tc.P.Y), p.Compress(), "%s msg %q", name, tc.Msg)
		}
	}
}

func TestEmptyMessage(t *testing.T) {
	schemes := []blst.Scheme{blst.Basic, blst.Augmentation, blst.ProofOfPossession}
	for _, msg := range [][]byte{nil, {}} {
		for _, scheme := range schemes {
			pk, err := minpk.GenerateKeyFrom(make([]byte, 32))
			require.NoError(t, err)
			sig := minpk.Sign(pk, msg, scheme)
			require.NoError(t, minpk.Verify(pk.PublicKey(), msg, sig, scheme))
			require.Error(t, minpk.Verify(pk.PublicKey(), []byte("x"), sig, scheme))

			sk, err := minsig.GenerateKeyFrom(make([]byte, 32))
			require.NoError(t, err)
			sig2 := minsig.Sign(sk, msg, scheme)
			require.NoError(t, minsig.Verify(sk.PublicKey(), msg, sig2, scheme))
			require.Error(t, minsig.Verify(sk.PublicKey(), []byte("x"), sig2, scheme))
		}
	}
}

// TestAggregateVerifyEmptyMessage covers the parallel path (more than one item)
// with one empty message.
func TestAggregateVerifyEmptyMessage(t *testing.T) {
	ikm := make([]byte, 32)
	k1, err := minpk.GenerateKeyFrom(ikm)
	require.NoError(t, err)
	ikm[0] = 1
	k2, err := minpk.GenerateKeyFrom(ikm)
	require.NoError(t, err)
	m1, m2 := []byte{}, []byte("second")
	agg, err := minpk.AggregateSignatures([]*minpk.Signature{
		minpk.Sign(k1, m1, blst.Basic),
		minpk.Sign(k2, m2, blst.Basic),
	})
	require.NoError(t, err)
	require.NoError(t, minpk.AggregateVerify([]*minpk.PubDigestPair{
		{Pub: k1.PublicKey(), Digest: m1},
		{Pub: k2.PublicKey(), Digest: m2},
	}, agg, blst.Basic))

	s1, err := minsig.GenerateKeyFrom(ikm)
	require.NoError(t, err)
	ikm[0] = 2
	s2, err := minsig.GenerateKeyFrom(ikm)
	require.NoError(t, err)
	agg2, err := minsig.AggregateSignatures([]*minsig.Signature{
		minsig.Sign(s1, m1, blst.Basic),
		minsig.Sign(s2, m2, blst.Basic),
	})
	require.NoError(t, err)
	require.NoError(t, minsig.AggregateVerify([]*minsig.PubDigestPair{
		{Pub: s1.PublicKey(), Digest: m1},
		{Pub: s2.PublicKey(), Digest: m2},
	}, agg2, blst.Basic))
}
