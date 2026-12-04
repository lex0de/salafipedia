// Shiapedia - Developed by lex0de (lex0de@tuta.com)
// shiapedia/internal/search/aliases.go

package search

import "strings"

// DictionaryVersion identifies the bounded set of reviewed navigation aliases.
const DictionaryVersion = "terminology-v2-imami"

type termGroup struct {
	spellings []string
	arabic    string
}

// Each group names one concept. Arabic and Latin spellings are opt-in alternatives.
var terminology = []termGroup{
	{[]string{"ahl al-bayt", "ahlul bayt"}, "أهل البيت"},
	{[]string{"imamah", "imamate"}, "الإمامة"},
	{[]string{"ismah", "isma"}, "العصمة"},
	{[]string{"adl"}, "العدل"},
	{[]string{"marja", "marjaʿ"}, "المرجع"},
	{[]string{"wilayah", "wilaya"}, "الولاية"},
	{[]string{"ghaybah", "ghayba"}, "الغيبة"},
	{[]string{"mahdawiyyah"}, "المهدوية"},
	{[]string{"tawalla"}, "التولي"},
	{[]string{"tabarra"}, "التبري"},
	{[]string{"ziyarat", "ziyarah"}, "الزيارة"},
	{[]string{"irfan", "ʿirfān"}, "العرفان"},
	{[]string{"tawhid", "tawheed", "tawḥīd"}, "التوحيد"},
	{[]string{"aqidah", "aqeedah", "ʿaqīdah"}, "العقيدة"},
	{[]string{"sunnah", "sunna"}, "السنة"},
	{[]string{"bidah", "bid'ah", "bidʿah"}, "البدعة"},
	{[]string{"shirk"}, "الشرك"},
	{[]string{"iman", "imaan"}, "الإيمان"},
	{[]string{"kufr"}, "الكفر"},
	{[]string{"manhaj"}, "المنهج"},
	{[]string{"salaf"}, "السلف"},
	{[]string{"fiqh"}, "الفقه"},
	{[]string{"usul al-fiqh", "usool al-fiqh"}, "أصول الفقه"},
	{[]string{"ijtihad"}, "الاجتهاد"},
	{[]string{"taqlid", "taqleed"}, "التقليد"},
	{[]string{"tazkiyah", "tazkiya"}, "التزكية"},
	{[]string{"adab"}, "الأدب"},
	{[]string{"tawassul"}, "التوسل"},
	{[]string{"shafa'ah", "shafaʿah"}, "الشفاعة"},
	{[]string{"istighathah"}, "الاستغاثة"},
	{[]string{"takfir", "takfeer"}, "التكفير"},
	{[]string{"ibadah", "ʿibādah"}, "العبادة"},
	{[]string{"salah", "salaah"}, "الصلاة"},
	{[]string{"taharah", "ṭahārah"}, "الطهارة"},
}

// Aliases returns alternatives for an entire curated term. It does not rewrite
// parts of a longer query or infer related religious concepts.
func Aliases(input string) []string {
	key := strings.Join(strings.Fields(Normalize(input)), " ")
	for _, group := range terminology {
		forms := append(append([]string(nil), group.spellings...), group.arabic)
		found := false
		for _, form := range forms {
			found = found || Normalize(form) == key
		}
		if found {
			seen := map[string]bool{key: true}
			var result []string
			for _, form := range forms {
				normalized := Normalize(form)
				if !seen[normalized] {
					result = append(result, form)
					seen[normalized] = true
				}
			}
			return result
		}
	}
	return nil
}
