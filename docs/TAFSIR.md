# Tafsir

`/tafsir?surah=112&ayah=1` lists admitted commentary units whose explicit source range contains that ayah. Quran readers link directly to this catalogue. A commentary may span multiple verses or surahs; a one-to-one relationship is not assumed.

Book JSONL records can carry `book_location.semantic` with `kind: tafsir`, an original `locator`, `first_surah`, `first_ayah`, `last_surah`, `last_ayah` and nonempty `evidence`. Both endpoints must be genuine Hafs keys and ordered. Publication binds these fields to the exact original record and review digest. The reader opens the immutable source context through the existing permission-aware document route.

Al-Mizan, Majma al-Bayan and Al-Tibyan are catalogue priorities. Al-Qummi, Al-Ayyashi and Al-Amthal remain acquisition priorities; incomplete translations and disputed attribution require individual documentation. No tafsir passages are currently admitted. `Al-Mizan 2:255` resolves only against explicit locators belonging to the identified Al-Mizan work, never against an arbitrary commentary.
