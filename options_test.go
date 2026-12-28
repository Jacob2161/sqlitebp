package sqlitebp

import (
	"errors"
	"strings"
	"testing"
)

func TestStringOptions(t *testing.T) {
	for _, tc := range []struct {
		key    string
		option func(string) Option
		value  string
	}{
		{"_journal_mode", WithJournalMode, "WaL"},
		{"_synchronous", WithSynchronous, "FuLL"},
		{"temp_store", WithTempStore, "FiLe"},
		{"_secure_delete", WithSecureDelete, "FaSt"},
	} {
		t.Run(tc.key, func(t *testing.T) {
			for _, input := range []string{tc.value, " \t" + tc.value + "\n "} {
				cfg := &openConfig{params: map[string]string{}, pragmas: map[string]string{}}
				if err := tc.option(input)(cfg); err != nil {
					t.Errorf("%q: %v", input, err)
					continue
				}
				got := cfg.params[tc.key]
				if tc.key == "temp_store" {
					got = cfg.pragmas[tc.key]
				}
				if want := strings.ToUpper(tc.value); got != want {
					t.Errorf("%q: got %q, want %q", input, got, want)
				}
			}

			for _, input := range []string{"", " \t ", " invalid ", tc.value[:1] + " " + tc.value[1:]} {
				cfg := &openConfig{params: map[string]string{}, pragmas: map[string]string{}}
				if err := tc.option(input)(cfg); !errors.Is(err, ErrInvalidConfigOption) {
					t.Errorf("%q: got %v, want ErrInvalidConfigOption", input, err)
				}
			}
		})
	}
}
