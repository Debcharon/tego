package i18n

import (
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestTranslations(t *testing.T) {
	if codes := Codes(); !slices.Equal(codes, []string{"en", "zh_cn", "zh_cn_moe"}) {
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
	for tag, want := range map[string]string{"zh": "zh_cn", "zh-Hans": "zh_cn", "ZH_TW": "zh_cn", "en-US": "en", "": "en", "fr": "en", "zho": "en"} {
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
