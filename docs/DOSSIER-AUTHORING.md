# Author a private research dossier

A dossier investigates one precise question or accurately attributed claim. Separate editorial observations, exact source selections, counterpositions and coverage limitations. Shiapedia never selects sources automatically or generates a doctrinal conclusion.

The available evidence-free outlines include `imamah-research`, `ghadir-khumm`, `hadith-al-thaqalayn`, `hadith-al-kisa`, `succession-after-prophet`, `divine-justice`, `ismah-research`, `occultation-research`, `ziyara-research`, `jafari-jurisprudence` and `comparative-theology`. Older outline IDs remain compatible. None contains a quotation, selected evidence or scholarly endorsement.

Create a new authoring file without overwriting an existing one:

```sh
cd "$HOME/Projects/shiapedia"
export SHIAPEDIA_DATA_DIR="$HOME/.local/share/shiapedia-production"
(
	set -euC
	umask 077
	./bin/shiapedia dossiers template --id imamah-research > "$SHIAPEDIA_DATA_DIR/imamah-research.json"
)
```

Open that file in your preferred text editor. Replace the clearly marked author, scope and limitation fields with actual editorial information. Do not insert source bodies as editorial prose. Save it, then use the same actual path:

```sh
./bin/shiapedia dossiers create --file "$SHIAPEDIA_DATA_DIR/imamah-research.json"
./bin/shiapedia dossiers pick --record '112:1-4' --source tanzil-uthmani-hafs
./bin/shiapedia dossiers add-evidence --id imamah-research --record '112:1-4' --source tanzil-uthmani-hafs
./bin/shiapedia dossiers show --id imamah-research
./bin/shiapedia dossiers validate --id imamah-research
```

The ayah range demonstrates exact selection, not an assertion that these verses establish the draft's argument. Choose each actual version, passage, relationship, reason and complete relevant context. The picker supports available Quran ranges, hadith numbering, stable citations and verified external references. Source and translation availability remain independently checked. Do not assign relevance from a keyword alone.

The portable schema-1 JSON contains title, slug, language, editorial author, question or attributed claim, scope, limitations, established topic IDs, ordered editorial sections and exact evidence selections. Evidence binds an immutable citation/version and passage ordinal, or a verified external catalogue identity. Optional excerpts are contiguous validated UTF-8 ranges; they never splice separate statements. Original source bodies are rendered dynamically under current permissions.

Editing an approved revision creates a new revision and requires a new exact-digest review. Private drafts do not appear in public routes or search. [Review and publication](DOSSIER-REVIEW.md), [historical complete format specification](legacy-salafipedia/DOSSIER-AUTHORING.md), [current policy](CONTENT_POLICY.md).
