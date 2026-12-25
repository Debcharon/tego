package i18n

import (
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestTranslations(t *testing.T) {
	if codes := Codes(); !slices.Equal(codes, []string{"en", "zh_cn", "zh_cn_moe", "zh_tw", "ru", "de"}) {
		t.Fatal(codes)
	}
	for _, code := range Codes() {
		t.Run(code, func(t *testing.T) {
			l := Get(code)
			if l.Code != code {
				t.Fatalf("got %q", l.Code)
			}
			checkFields(t, code, reflect.ValueOf(l).Elem(), reflect.ValueOf(english))
		})
	}
}

var formatVerb = regexp.MustCompile("%[^%a-zA-Z]*[a-zA-Z%]")

// Walk every group so new fields automatically participate in the checks.
func checkFields(t *testing.T, path string, got, reference reflect.Value) {
	t.Helper()
	for i := 0; i < got.NumField(); i++ {
		name := path + "." + got.Type().Field(i).Name
		field := got.Field(i)
		switch field.Kind() {
		case reflect.Struct:
			checkFields(t, name, field, reference.Field(i))
		case reflect.String:
			text := field.String()
			if strings.TrimSpace(text) == "" {
				t.Errorf("%s is empty", name)
			}
			want := formatVerb.FindAllString(reference.Field(i).String(), -1)
			if verbs := formatVerb.FindAllString(text, -1); !slices.Equal(verbs, want) {
				t.Errorf("%s has placeholders %v, want %v", name, verbs, want)
			}
		default:
			t.Errorf("%s has unsupported type %s", name, field.Type())
		}
	}
}

func TestLocaleSelection(t *testing.T) {
	for tag, want := range map[string]string{
		"zh": "zh_cn", "zh-Hans": "zh_cn", "zh-CN": "zh_cn", "zh-SG": "zh_cn", "zh-Hans-HK": "zh_cn",
		"zh-Hant": "zh_tw", "zh_hant_CN": "zh_tw", "ZH_TW": "zh_tw", "zh-HK": "zh_tw", "zh-MO": "zh_tw",
		"ru": "ru", "RU-ru": "ru", "de": "de", "de_AT": "de", "de-CH": "de",
		"en-US": "en", "": "en", "fr": "en", "zho": "en", "rus": "en", "deu": "en",
	} {
		if got := Detect(tag); got != want {
			t.Errorf("Detect(%q) = %q, want %q", tag, got, want)
		}
	}
	for _, code := range []string{"", "unknown"} {
		if Get(code).Code != "en" {
			t.Errorf("expected English fallback for %q", code)
		}
	}
}
