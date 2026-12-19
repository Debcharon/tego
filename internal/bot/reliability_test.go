package bot

import (
	"strings"
	"testing"
	"time"

	"github.com/Debcharon/tego/internal/i18n"
)

func TestVisitorDisclosure(t *testing.T) {
	for _, lang := range []string{"en", "zh_cn", "zh_cn_moe"} {
		l, err := i18n.Load(lang)
		if err != nil {
			t.Fatal(err)
		}
		for _, k := range []string{"help_user", "start", "verification_required"} {
			if !strings.Contains(l[k], "ID") || strings.Contains(l[k], "匿名") || strings.Contains(l[k], "anonymously") {
				t.Errorf("%s/%s missing disclosure", lang, k)
			}
		}
	}
}

func TestRefreshNearExpiry(t *testing.T) {
	b, _ := testBot(t)
	now := time.Now().Unix()
	_, expires, _, err := b.store.Challenge(2, now-599)
	if err != nil {
		t.Fatal(err)
	}
	_, renewed, _, err := b.store.Challenge(2, now)
	if err != nil {
		t.Fatal(err)
	}
	if renewed <= expires || renewed != now+600 {
		t.Fatal("near-expiry button reused")
	}
}
