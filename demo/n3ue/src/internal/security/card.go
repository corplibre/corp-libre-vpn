package security

// USIM_CARD_URL が指定されている時は、K／OPc を使わず、eUICC（USIM）の AUTHENTICATE の応答だけで認証する。

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

var cardURL = os.Getenv("USIM_CARD_URL")

var card struct{ res, ck, ik, auts []byte }

func (ue *RanUeContext) cardVerifyAUTN(autn, rand []byte) (int, error) {
	body, _ := json.Marshal(map[string]string{"rand": hex.EncodeToString(rand), "autn": hex.EncodeToString(autn)})
	client := &http.Client{Timeout: 10 * time.Second}
	base := cardURL
	if name, ok := strings.CutPrefix(cardURL, "unix:"); ok { // 端末内の UNIX ソケット（@ 始まりは abstract）
		client.Transport = &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", name)
		}}
		base = "http://usim"
	}
	resp, err := client.Post(base+"/authenticate", "application/json", bytes.NewReader(body))
	if err != nil {
		return AuthParameterError, fmt.Errorf("card: %v", err)
	}
	defer resp.Body.Close()
	var a map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&a); err != nil {
		return AuthParameterError, fmt.Errorf("card: %v", err)
	}
	dec := func(k string) []byte { b, _ := hex.DecodeString(a[k]); return b }
	switch {
	case a["res"] != "":
		card.res, card.ck, card.ik = dec("res"), dec("ck"), dec("ik")
		return AuthSuccess, nil
	case a["auts"] != "":
		card.auts = dec("auts")
		return SQNOutOfSync, fmt.Errorf("card requests resynchronisation")
	case a["error"] == "9862":
		return MACFailure, fmt.Errorf("card: MAC failure")
	}
	return AuthParameterError, fmt.Errorf("card: %s", a["error"])
}
