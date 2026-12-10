package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type spotifyTOTPSecret struct {
	version string
	secret  string
}

var spotifyTOTPSecrets = []spotifyTOTPSecret{
	{"61", `,7/*F("rLJ2oxaKL^f+E1xvP@N`},
	{"60", `OmE{ZA.J^":0FG\\Uz?[@WW`},
	{"59", `{iOFn;4}<1PFYKPV?5{%u14]M>/V0hDH`},
}

func spotifySecret(version string) (string, bool) {
	for _, totp := range spotifyTOTPSecrets {
		if totp.version == version {
			return totp.secret, true
		}
	}
	return "", false
}

const deviceIDBytes = 16

func spotifyClientTokenPayload() ([]byte, error) {
	deviceID := make([]byte, deviceIDBytes)
	_, _ = rand.Read(deviceID)
	r0, err := json.Marshal(map[string]any{
		"client_data": map[string]any{
			"client_version": spotifyWebClientVer,
			"client_id":      spotifyWebClientID,
			"js_sdk_data": map[string]any{
				"device_brand": "unknown",
				"device_model": "unknown",
				"os":           "unknown",
				"os_version":   "unknown",
				"device_id":    hex.EncodeToString(deviceID),
				"device_type":  "computer",
			},
		},
	})
	if err != nil {
		return r0, fmt.Errorf("marshal: %w", err)
	}
	return r0, nil
}

const (
	totpPeriodSeconds  = 30
	totpModulus        = 1000000
	totpOffsetMask     = 0x0F
	totpTruncatedBytes = 4
	totpSignBitMask    = 0x7FFFFFFF
	totpSecretXorCycle = 33
	totpSecretXorBase  = 9
)

func spotifyTOTP(secret string, unixSeconds int64) string {
	var key strings.Builder
	for i := range len(secret) {
		key.WriteString(strconv.Itoa(int(secret[i]) ^ (i%totpSecretXorCycle + totpSecretXorBase)))
	}
	var counter [8]byte
	binary.BigEndian.PutUint64(counter[:], uint64(unixSeconds)/totpPeriodSeconds)
	mac := hmac.New(sha1.New, []byte(key.String()))
	mac.Write(counter[:])
	digest := mac.Sum(nil)
	offset := digest[len(digest)-1] & totpOffsetMask
	code := binary.BigEndian.Uint32(digest[offset:offset+totpTruncatedBytes]) & totpSignBitMask
	return fmt.Sprintf("%06d", code%totpModulus)
}
