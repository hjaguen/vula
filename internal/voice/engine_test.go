package voice

import "testing"

func TestCleanTranscription(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"  Hola mundo  ", "Hola mundo"},
		{"[BLANK_AUDIO]", ""},
		{"[Música]", ""},
		{"(silencio)", ""},
		{"[Silence]", ""},
		{".", ""},
		{"...", ""},
		{" , ", ""},
		{"   ", ""},
	}

	for _, tt := range tests {
		got := cleanTranscription(tt.input)
		if got != tt.want {
			t.Errorf("cleanTranscription(%q) = %q; want %q", tt.input, got, tt.want)
		}
	}
}

func TestIsExitPhrase(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"Salir.", true},
		{"eso es todo", true},
		{"Muchas gracias, adiós!", true},
		{"hasta luego", true},
		{"Chao", true},
		{"Cómo actualizo Ubuntu", false},
		{"", false},
	}

	for _, tt := range tests {
		got := IsExitPhrase(tt.input)
		if got != tt.want {
			t.Errorf("IsExitPhrase(%q) = %v; want %v", tt.input, got, tt.want)
		}
	}
}
