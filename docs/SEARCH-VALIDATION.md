# Search validation

Current executed checks and measured timings are in [VALIDATION.md](VALIDATION.md) and [PERFORMANCE.md](PERFORMANCE.md). The original M5a and M6b observations are preserved as [historical search validation](legacy-salafipedia/SEARCH-VALIDATION.md); their coverage and provider state must not be treated as today's inventory.

The converted test suite retains exact literal postfiltering, Arabic combining-mark behavior, meaningful letter distinctions, safe FTS compilation, deterministic ranking, bounded cursors, cancellation, current rights, historical citations, provider expiry and catalogue-generation invalidation. New tests cover Persian distinctions, explicit comparative scope, Four Books numbering, semantic locator ownership and unavailable Imami references. The search compiler fuzzer passed 210,808 cases in its recorded run.

Actual browser and HTTP tests used a verified private restore. Quran references and original Arabic reading function. New OpenITI books remain unapproved staging, so no retrieval result is claimed for their bodies. English Quran display remains held pending the explicit provider refresh. The benchmark reports those limits rather than treating empty book/translation queries as real admitted-text performance. No local request silently sends queries to an external provider.
