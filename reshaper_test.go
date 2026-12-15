package go_arabic_reshaper

import (
	"testing"
)

func TestArabic(t *testing.T) {
	reshaper := NewArabicReshaper()
	if reshaper.Reshape("السلام عليكم") == "ﺍﻟﺴﻠﺎﻣ ﻋﻠﻴﻜ\uFEE2" {
		t.Log("OK")
	} else {
		t.Error("Not OK")
	}
}
func TestKurdish(t *testing.T) {
	Kurdish := NewArabicReshaper(ArabicReshaper{
		Language: "Kurdish",
	})
	if Kurdish.Reshape("ڕاڤیار سەربەست طاهر") == "ڕاﭬﯿﺎر ﺳ\uE000رﺑ\uE000ﺳﺖ ﻃﺎھ\uFEAE" {
		t.Log("OK")
	} else {
		t.Error("Not OK")
	}
}
func TestRemoveHarakat(t *testing.T) {
	RemoveHarakat := NewArabicReshaper(ArabicReshaper{
		Delete_harakat: true,
	})
	if RemoveHarakat.Reshape("فَتْحَة") == "ﻓﺘﺤ\uFE94" {
		t.Log("OK")
	} else {
		t.Error("Not OK")
	}

}

// The last letter of the input has nothing on its right to connect to, so it
// takes the final form only when the letter before it connects forward.
// Every case below ends the string, and every one of them came out isolated
// before the fix, even where the letter before it was shaped initial.
func TestLastLetterTakesFinalForm(t *testing.T) {
	reshaper := NewArabicReshaper()
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"beh beh", "\u0628\u0628", "\uFE91\uFE90"},
		{"beh alef", "\u0628\u0627", "\uFE91\uFE8E"},
		{"beh alef maksura", "\u0628\u0649", "\uFE91\uFEF0"},
		{"beh seen meem", "\u0628\u0633\u0645", "\uFE91\uFEB4\uFEE2"},
		{"single beh stays isolated", "\u0628", "\uFE8F"},
		{"trailing space does not change the letter before it", "\u0628\u0628 ", "\uFE91\uFE90 "},
	}
	for _, c := range cases {
		if got := reshaper.Reshape(c.in); got != c.want {
			t.Errorf("%s: Reshape(%q) = %q, want %q", c.name, c.in, got, c.want)
		}
	}
}
