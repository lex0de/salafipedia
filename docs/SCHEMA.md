# Schema

Migrations 001-008 are preserved byte-for-byte. Migration 009 adds three typed extensions to the existing catalogue:

- `source_traditions`: editorial `shared`, `imami` or `comparative` membership, independent of rights.
- `person_roles`: source-backed prophet, Ahl al-Bayt, Imam, scholar and marja roles on shared agent identities.
- `scholarly_locators`: immutable version-specific tafsir ranges, Nahj categories, devotional occasions and ruling classifications, with original locators and evidence.

Lookup indexes bound catalogue and verse-range reads. No source quotation is duplicated into these tables. The existing permission views are reproduced with the additional explicitly pinned OpenITI v2 parser contract; existing rights, release admissions, component checks, withdrawals and provider conditions remain enforced.

Old backup verification accepts a verified supported migration prefix, while live application verification requires all current migrations. Migration does not rewrite original passages, exact validation reports, approvals or citations. Registry synchronization preserves unchanged legacy source specifications.
