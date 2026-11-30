// Salafipedia - Developed by lex0de (lex0de@tuta.com)
// salafipedia/internal/quran/quran_test.go

package quran

import "testing"

func TestReferences(t *testing.T) {
	for _, tc := range []struct {
		input              string
		surah, first, last int
	}{
		{"2:255", 2, 255, 255}, {"٢:٢٥٥", 2, 255, 255}, {"۲:۲۵۵", 2, 255, 255}, {"Quran 2:255", 2, 255, 255}, {"Qur'an 2:255", 2, 255, 255}, {"Al-Baqarah 255", 2, 255, 255}, {"Al Baqarah 255", 2, 255, 255}, {"البقرة 255", 2, 255, 255}, {"112", 112, 0, 0}, {"112:1-4", 112, 1, 4}, {"Al-Ikhlaas", 112, 0, 0},
	} {
		t.Run(tc.input, func(t *testing.T) {
			ref, recognized, err := Resolve(tc.input)
			if err != nil || !recognized || ref.Surah != tc.surah || ref.First != tc.first || ref.Last != tc.last {
				t.Fatalf("%+v %v %v", ref, recognized, err)
			}
		})
	}
	for _, input := range []string{"0:1", "115", "2:287", "112:4-1", "112:1-5", "2:", "Quran wrong:1", "2:1-2-3"} {
		if _, recognized, err := Resolve(input); !recognized || err == nil {
			t.Fatal("invalid reference accepted", input)
		}
	}
	for _, input := range []string{"Al Bakara 255", "body:secret OR 1=1", "quiet library", ""} {
		if _, recognized, _ := Resolve(input); recognized {
			t.Fatal("non-reference inferred", input)
		}
	}
	surahs, err := Catalogue()
	if err != nil || len(surahs) != 114 || surahs[1].Count != 286 || surahs[111].Count != 4 {
		t.Fatal("metadata", err)
	}
}

func FuzzReference(f *testing.F) {
	f.Add("٢:٢٥٥")
	f.Add("112:1-4")
	f.Fuzz(func(t *testing.T, input string) {
		ref, ok, err := Resolve(input)
		if ok && err == nil && len(ref.Choices) == 0 {
			if ref.Surah < 1 || ref.Surah > 114 {
				t.Fatal(ref)
			}
			_ = ref.Path()
		}
	})
}
