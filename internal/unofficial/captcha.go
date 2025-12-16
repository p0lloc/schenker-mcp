package unofficial

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math"
	"math/big"
)

// Contains code for solving the captchas from Schenker's public tracking website automatically.
// This is only for demonstration and the official Schenker API should be used whenever possible

type PuzzleEntry struct {
	JWT    string
	Puzzle []byte
}

type SolutionEntry struct {
	JWT      string `json:"jwt"`
	Solution string `json:"solution"`
}

// toBigEndianInt mimics the JS big integer building from Uint8Array
func toBigEndianInt(b []byte) *big.Int {
	n := big.NewInt(0)
	for i := len(b) - 1; i >= 0; i-- {
		n.Mul(n, big.NewInt(256))
		n.Add(n, big.NewInt(int64(b[i])))
	}
	return n
}

// makeNonce returns 8-byte nonce
func makeNonce(v uint64) []byte {
	b := make([]byte, 8)
	for i := 0; i < 8; i++ {
		b[i] = byte(v & 0xFF)
		v >>= 8
	}
	return b
}

func buildThreshold(puzzle13, puzzle14 int8) *big.Int {
	// r = 8 * (t - 3)
	r := uint64(8 * (int(puzzle13) - 3))

	// e = 2^r
	e := new(big.Int).Lsh(big.NewInt(int64(puzzle14)), uint(r))

	return e
}

func hashCompare(puzzle []byte, nonce []byte) *big.Int {
	combined := make([]byte, 40)
	copy(combined[:32], puzzle)
	copy(combined[32:], nonce)

	h1 := sha256.Sum256(combined)
	h2 := sha256.Sum256(h1[:])

	return toBigEndianInt(h2[:])
}

func solveOne(puzzle []byte) (string, error) {
	if len(puzzle) < 15 {
		return "", errors.New("invalid puzzle")
	}

	threshold := buildThreshold(int8(puzzle[13]), int8(puzzle[14]))

	for nonce := uint64(0); nonce < math.MaxUint64; nonce++ {
		n := makeNonce(nonce)
		hashVal := hashCompare(puzzle, n)

		if hashVal.Cmp(threshold) < 0 {
			// JS returns btoa(String.fromCharCode(...bytes))
			return base64.StdEncoding.EncodeToString(n), nil
		}
	}

	return "", errors.New("no nonce found")
}

func SolveCaptcha(encoded string) (string, error) {
	// decode received top-level Base64
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}

	// split the comma-joined JWTs
	parts := bytes.Split(raw, []byte(","))
	puzzles := make([]PuzzleEntry, 0, len(parts))

	// Parse each JWT payload and extract puzzle bytes
	for _, p := range parts {
		seg := bytes.Split(p, []byte("."))
		if len(seg) < 2 {
			return "", errors.New("invalid jwt format")
		}

		payloadB64 := seg[1]
		payloadJSON, err := base64.RawStdEncoding.DecodeString(string(payloadB64))
		if err != nil {
			return "", err
		}

		var payload struct {
			Puzzle string `json:"puzzle"`
		}
		if err := json.Unmarshal(payloadJSON, &payload); err != nil {
			return "", err
		}

		puzzleBytes, err := base64.StdEncoding.DecodeString(payload.Puzzle)
		if err != nil {
			return "", err
		}

		puzzles = append(puzzles, PuzzleEntry{
			JWT:    string(p),
			Puzzle: puzzleBytes,
		})
	}

	results := make([]SolutionEntry, len(puzzles))

	for i, entry := range puzzles {
		sol, err := solveOne(entry.Puzzle)
		if err != nil {
			return "", err
		}

		results[i] = SolutionEntry{
			JWT:      entry.JWT,
			Solution: sol,
		}
	}

	out, err := json.Marshal(results)
	if err != nil {
		return "", err
	}

	// Convert to Base64 again
	return base64.StdEncoding.EncodeToString(out), nil
}
