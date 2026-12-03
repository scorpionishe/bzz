# Bzz

[![Go Version](https://img.shields.io/badge/go-1.26+-blue.svg)](https://golang.org)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Platform: macOS](https://img.shields.io/badge/platform-macOS-lightgrey.svg)](https://www.apple.com/macos/)
[![Build Status](https://img.shields.io/badge/build-passing-brightgreen.svg)](#building-from-source)

Automatic keyboard layout switcher for macOS. Types "ghbdtn" in QWERTY by mistake? Bzz instantly converts it to "привет" before you hit Enter.

![Bzz demo](docs/demo.gif)

> **Bzz is the open-source MIT alternative to Caramba Switcher** for macOS users who need automatic Cyrillic↔Latin layout switching — a 98K-word morphological dictionary, on-device only (no telemetry), and a one-time 490 ₽ price for Pro features instead of a yearly subscription. It also fills the gap left by Punto Switcher, which has been abandoned for macOS since 2017.

## Changes in this fork

This fork ([scorpionishe/bzz](https://github.com/scorpionishe/bzz)) makes Bzz **layout-neutral** and hardens the manual hotkey:

- **Never switches your system input source.** Upstream cycled the active macOS layout to the *next* source after every correction. That "wandered" across mixed-language sentences and broke whenever you have more than two selectable sources (e.g. ABC + Russian + the Character Viewer), landing on the wrong layout and garbling every other word. This fork only rewrites the *text* in place — for both auto-correction and the `Cmd+Shift+X` manual hotkey — and leaves the active layout alone (classic Punto-style behavior). You keep typing in one layout; Bzz just fixes the words.
- **Hardened `Cmd+Shift+X`.** It releases stuck modifiers before and after the conversion, so a *synthetic* hotkey (e.g. one remapped from Caps Lock via Karabiner) can no longer leak `Shift` into the internal `Cmd+C` (the "no selection detected" failure) or leave `Cmd` logically held, which used to turn your next Space into `Cmd+Space` (Spotlight). It also clears the auto-correction buffer when triggered, so the following space can't re-fire on the stale keystrokes and double-convert (`привет` → `привета`).
- **Configurable hotkey** (`hotkey:` in config) plus smarter trailing punctuation. The manual-convert shortcut can be any combo or a single key like `f18`; mapping a Caps Lock tap to `f18` drops the stray-`x`/modifier leaks entirely. Trailing punctuation that doubles as a Russian letter (`. = ю`, `, = б`) is kept as punctuation when the word is otherwise valid — `ltkf,` → `дела,`, `gtxfnf.` → `печатаю`, `ghbdtn.` → `привет` — in both auto and manual paths.

### New in v0.9.6

- **A panel positioned like AdSilencio.** Bzz now displays its commands in a separate nonactivating panel, centered under the icon on its display. The visible panel uses the same 7 pt anchor gap and screen clamping as AdSilencio, without native popup content/frame offsets. Existing commands, checkmarks, flags, keyboard navigation and Accessibility entry points are retained.

### New in v0.9.5

- **Preserve the bottom menu padding.** Removed the custom native menu confinement that clipped the last item's selection highlight on macOS 27. The popup point retains space for the outer frame below the menu bar on the icon's display.

### New in v0.9.4

- **Keep the popup below the menu bar.** The native menu's outer frame is confined to the usable area of the display containing Bzz's icon, including external monitors. Its anchor is refreshed immediately before opening.

### New in v0.9.3

- **Menu-bar clicks without the system oval.** On macOS 27, pressing and holding Bzz's flag no longer adds the system highlight around it. The existing flag artwork, native menu, settings and actions are preserved, along with keyboard and Accessibility activation. [Frame-by-frame evidence and verification limits](tests/menubar/README.md).

### New in v0.9.2

- **Switch mode now covers the manual hotkey.** With `switch_layout` on ("Менять раскладку" in the tray), the hotkey used to convert the word but leave the layout alone, so finishing the word went wrong again: `сду` + hotkey → `cle`, then `ar` came out as `cleфк`. The manual flip — of the word being typed and of a selection — now moves the input source like an automatic fix does, and keys typed while the flip is in progress are retyped on the new layout. The default layout-neutral mode is unchanged.
- **A word flipped mid-way stays one word.** After `щер` + hotkey → `oth`, Bzz used to forget the flipped part and judge only what came next: `er` on its own looks like a wrong-layout `ук`, so the space turned it into `othук`. The flipped part now stays in the word buffer, the whole word is settled at the boundary without the detector, and letters typed after the flip in the old layout follow the flipped part (`oth` + `ук` → `other`) — so flipping mid-word ends where typing the whole word and letting Bzz flip it does. Learning also waits for the finished word: flipping `сду` mid-way three times used to teach the fragment rule `сду` → `cle`; now it teaches `сдуфк` → `clear`. A second press before the word ends flips it back.
- **Tidier tray menu.** The "Не исправлять: <app>" item shows its state with the standard checkmark, aligned with the other toggles, instead of a `✓` inside the title; the pause item and the time-saved line lost their leading glyphs, so every title starts in the same column.

### New in v0.9.1

- **Ten more words the spell corrector must not touch.** Checked the whole VS Code `cSpell.userWords` list (365 Cyrillic words) against `Bzz -spell`: almost all of it was already left alone, but ten stems were being "fixed" into unrelated words — `аутлет` → `атлет`, `лоферы` → `шоферы`, `пиарка` → `парка`, `проджект` → `прожект`, `прокидывание` → `опрокидывание`, `стубов` → `срубов`, `трекать` → `трескать`, `затрекать` → `затекать`, and the surname `Червоный` → `Червонный`. They are now in `dicts/ru_extra.txt`, so every inflected form is exempt.

### New in v0.9.0

- **Time-saved counter** ([#36](https://github.com/scorpionishe/bzz/issues/36)). Every automatic fix is credited with the manual round trip it spared — spotting the wrong word and selecting it (1.5 s), switching the layout and back (0.5 s), retyping it (0.25 s per letter) — minus Bzz's own retype (0.3 s); a five-letter word comes out at about 3 s. Reverting a fix (hotkey, retyping the original) takes the same amount back. The running total shows in the tray menu and in the About panel as `⏱ с 17.09.2026 — сэкономлено 2 ч 15 мин`, counted from the first launch of this version and stored in `stats.json` next to `exceptions.json`.

### New in v0.8.6

- **Learning no longer turns a revert into a rule.** Flipping back a word Bzz had converted on its own — `ns` → `ты` by the dictionary, then the hotkey on `ты` to get `ns` back — was recorded as a *positive* signal for `ты` once the 30-second revert window had passed, and after three such flips Bzz learned a `ты` → `ns` rule that fired on every real `ты` (same story for `ща`/`of`, `re`/`ку`). A manual flip whose result Bzz would itself convert back into the flipped word is now counted as a revert of that conversion, whenever it happens: three of them retire the rule or add the word the user actually wants left alone (`ns`) to the exceptions. Rules learned this way before the fix are dead weight; drop them with `Bzz -forget-learned <word>`.

### New in v0.8.4

- **New app icon.** White `bzz` wordmark on a blue-to-violet gradient tile, still generated as vector art at build time (`scripts/gen_icon.py`), so it is crisp at every size.

### New in v0.8.3

- **Spell check sees words with punctuation attached.** `превет,` `превет.` `превет!` were never checked: the comma and dot keys double as Russian letters and stay inside the buffered word, `!`/`?` are folded into it. The punctuation is now split off for the checker and retyped with the fix (`превет,` → `привет,`), on the space and Enter paths alike.

### New in v0.8.2

- **Spell check stops "fixing" real words.** On a sample of the author's own writing 83% of automatic corrections were wrong: inflected forms the macOS dictionary lacks (`трафика` → `трафик`, `виртуальной` → `виртуально`), names (`Димке` → `Диске`), anglicisms (`бакет` → `пакет`). A word whose lemma the system accepts is no longer corrected by adding or dropping a letter, Capitalized name forms are left alone, `-нно`/`-но` adverbs and `ё` are never "fixed", and `dicts/ru_extra.txt` grew by ~110 IT terms. Proper nouns now count as candidates (`Масква` → `Москва`, `Рассия` → `Россия`) and short-stem collisions no longer pick a non-word (`фразо` → `фраза`, `потак` → `поток`). False corrections on that sample dropped from 239 to 35 while real typos still fix.
- **Enter keeps its modifiers.** Shift+Enter / Option+Enter after a corrected word are re-sent as pressed, so Shift+Enter in Telegram or Slack stays a line break; Enter is intercepted only when a fix actually exists.
- **Boundary characters survive a correction.** `превет-пока` keeps its hyphen, `(превет)` its bracket — the character that ended the word is retyped instead of a space, for spelling and layout fixes alike.

### New in v0.8.1

- **Spell check catches inflected forms and weighs the error type.** `зоказов` → `заказов`, `тавары` → `товары`, `которрых` → `которых` were left alone because the frequency list only has lemmas; candidates are now recognised through their stem, ranked with a typo-vs-slip error model, and IT anglicisms / chat slang (`dicts/ru_extra.txt`) are never touched in any inflection.

### New in v0.8

- **Spell check** ([#21](https://github.com/scorpionishe/bzz/issues/21)). Russian words the layout detector leaves alone are now spell-checked: `колличество` → `количество`, `инжинер` → `инженер`, `сдесь` → `здесь`. Only near-certain fixes fire — one edit away, single confident candidate — everything else (anglicisms like `ресайз`, slang like `нравица`) is left untouched. Powered by the macOS system spell checker, so no extra dictionary in the binary. Toggle from the tray ("Проверять орфографию") or `spellcheck:` in config; revert with the hotkey, 3 reverts = personal dictionary. See [Spell Check](#spell-check).

### New in v0.7.2

- **`ЮЮ` → `>>`.** The `>>` operator typed with the layout still in Russian comes out as `ЮЮ` (Shift+`.` is `Ю` there) — it now converts to `>>`. Uppercase only; `юю` is left alone.

### New in v0.7.1

- **Abbreviation dots on the Russian layout.** `т.д.` typed with the layout still in Russian comes out as `тюдю` (the `.` key is `ю` there) — it now converts to `т.д.`, the same way `n.l.` does from QWERTY.

### New in v0.7

- **Adaptive learning** ([#1](https://github.com/scorpionishe/bzz/issues/1)). Bzz now learns personal rules from the manual-convert hotkey: flip the same untouched word 3 times → it auto-converts from then on; flip an auto-conversion back 3 times → the rule is dropped and the word goes to exceptions. Guarded against accidental rules (letters-only single-script words, dedup window, instant flip-back cancels the signal). Stored in `learned.json`; managed via `learn`/`learn_threshold` in config and `-list-learned` / `-forget-learned` / `-clear-learned` CLI flags. See [Adaptive Learning](#adaptive-learning).
- **Hotkey revert replaces Cmd+Z.** A bare hotkey press (nothing typed, nothing selected) within 5 seconds of a correction flips it back. Cmd+Z is no longer intercepted and stays the app's own undo.

### New in v0.6.1

- **Fixed the silent random quits.** Bzz occasionally vanished from the menu bar with no error and no crash report. The cause: the TIS input-source API (`TISCopyCurrentKeyboardInputSource` / `TISSelectInputSource`) is main-thread-only on modern macOS — its lazy cache-refresh paths assert the main dispatch queue and abort the process when hit from another thread ("BUG IN CLIENT OF LIBDISPATCH"). Bzz queried it from the event-tap thread on every word boundary. The active-layout check now reads an atomic cache refreshed on the main thread by the existing layout-change observer, and layout switching hops to the main queue.

### New in v0.5

- **Manual flips for Russian-layout symbols** (via the convert hotkey — CAPS/`f18` or `Cmd+Shift+X`): `№` → `#`, `;` → `*`, `]` → `` ` ``. These are positional flips of the macOS "Russian" layout: `Shift+3` gives `№` where EN has `#`, `Shift+8` gives `;` where EN has `*`, and the key left of `1` gives `]` where EN has `` ` ``. Bzz tells a `;` typed as `Shift+8` on the Russian layout apart from a `;` typed on the semicolon key in EN (and likewise `]` from the grave key vs the `ъ` key) by the physical keycode, so the old letter flips (`;` → `ж`, `]` → `ъ`) keep working exactly as before. `№` also counts as Russian-layout evidence in selections — select `№5`, hit the hotkey, get `#5`.

### New in v0.4

- **Shortcut keystrokes no longer pollute the word buffer.** A stray `c`/`v` from `Cmd+C`/`Cmd+V` used to linger in the buffer and get "corrected" at the next boundary — paste a value into a rename field, press Enter, and it turned into `с`. Any keystroke with `Cmd`/`Ctrl` held now clears the buffer and passes through.
- **Abbreviation dictionary.** Russian abbreviations typed on QWERTY convert with the dots preserved: `n.l.` → `т.д.` (plus `т.п. т.е. т.к. др. пр.`). Handled before the URL/two-dot skip heuristic, on both the space and Enter paths.
- **Context-aware detection** (`context_aware`, on by default). Recent-word language context plus an *impossible-in-English* trigram check (with Russian-plausibility gating) catches short wrong-layout fragments that aren't in the dictionary — e.g. `ddj` → `вво`.
- **Optional layout-switch mode** (`switch_layout`, off by default). When on, a correction also moves the macOS input source to match (classic Punto "switch"), targeting the layout directly instead of the old buggy cycle. Off = layout-neutral (default).
- **Flag tray icon + settings submenu.** The menu-bar glyph shows the active layout (🇷🇺 / 🇬🇧, 💤 when paused) and updates live on layout change. The tray menu has toggles for *Switch layout* / *Context-aware* and a *"Don't correct: <app>"* item that adds/removes the frontmost app from `excluded_apps`.

See the fork's commit history on the `main` branch. The build is ad-hoc signed (not notarized) — see [Installation](#installation) for the Gatekeeper/quarantine step.

## Features

- **Instant auto-correction**: Detects wrong keyboard layout and fixes on the fly
- **Smart dictionary**: 98K Russian words with Snowball stemmer for accurate detection
- **Fuzzy matching**: Catches typos within 1 character edit distance
- **Context-aware**: Recent-word context + impossible-in-English combo detection (`ddj` → `вво`), plus Russian/English guards to avoid false positives
- **Abbreviations**: `n.l.` → `т.д.` and friends, with dots preserved; also `тюдю` → `т.д.` (dots hit on the Russian layout) and `ЮЮ` → `>>` (uppercase only)
- **Russian-symbol flips**: `№` → `#`, `;` → `*`, `]` → `` ` `` on the manual hotkey, keycode-aware so EN-typed `;`/`]` still flip to `ж`/`ъ`
- **Spell check**: fixes near-certain Russian misspellings (`колличество` → `количество`) via the macOS system checker; ambiguous words and anglicisms are left alone
- **Revert in 5 seconds**: bare hotkey press to flip the last correction back
- **Adaptive learning**: 3 manual flips of a word → personal auto-convert rule; 3 reverts → exception (`learned.json`)
- **Optional layout-switch mode**: also switch the system input source on a correction (`switch_layout`), or stay layout-neutral (default)
- **Flag tray icon**: shows the active layout (🇷🇺 / 🇬🇧, 💤 paused); toggles + per-app exclusions live in the tray menu
- **Auto-start**: Launches automatically at login via LaunchAgent
- **Lightweight**: universal (arm64 + Intel) ~4 MB binary, minimal CPU usage

## Requirements

- **macOS 10.15+**
- **Accessibility permission** (required for keyboard interception)

Windows support is planned.

## Installation

### Download Pre-built Binary (Recommended)

1. Download the latest `.dmg` from [Releases](https://github.com/scorpionishe/bzz/releases) (universal — Apple Silicon + Intel)
2. Open the DMG and drag **Bzz** to Applications
3. **Clear the Gatekeeper quarantine** (the build is ad-hoc signed, not notarized, so this one-time step is required):
   ```bash
   xattr -dr com.apple.quarantine /Applications/Bzz.app
   ```
   Or via GUI: **System Settings → Privacy & Security** → scroll to the "Bzz was blocked…" row → **Open Anyway**.
4. Launch Bzz, then grant **Accessibility**: macOS prompts for **System Settings → Privacy & Security → Accessibility** — enable Bzz (add `/Applications/Bzz.app` with `+` if it's not listed) and relaunch.

### Build from Source

**Requirements**: Go 1.26+ and `make`

```bash
git clone https://github.com/scorpionishe/bzz.git
cd bzz
make app             # Creates Bzz.app in ./build/
make install         # Copies to ~/Applications/
make dmg-universal   # Universal (arm64 + Intel) DMG for distribution
```

Or build the binary only:

```bash
go build -ldflags="-s -w" -o Bzz .
./Bzz
```

## First Run

1. **Grant Accessibility permission**:
   - Go to **System Settings → Privacy & Security → Accessibility**
   - Add Bzz to the allowed apps list
   - Restart Bzz if needed

2. **Configure (optional)**:
   - Bzz creates `~/Library/Application Support/Bzz/config.yaml` on first run
   - Default settings work for most users — no action required

3. **Check tray icon**:
   - Look for the Bzz icon in the menu bar (top-right corner)
   - Flag of the active layout (🇷🇺 / 🇬🇧) = active, 💤 = paused

## Usage

### Automatic Correction

Just type normally. Bzz watches for wrong keyboard layout:

```
Type: ghbdtn [Space]     → Auto-corrects to: привет
Type: GHBDTN [Space]     → Auto-corrects to: ПРИВЕТ
Type: Lfvecz, [Enter]    → Auto-corrects to: Привет, [then submits]
```

**When does it correct?**
- When you press Space, Enter, or punctuation (. , ! ? ; : ' ")
- If the word is in the Russian dictionary
- Or within 1 typo of a known Russian word (6+ characters)

### Revert

Press the manual-convert hotkey (default `f18`) with nothing selected within
**5 seconds** of a correction to revert it (Cmd+Z is not intercepted — it stays
the app's own undo):

```
ghbdtn [Space] → привет
[f18]          → ghbdtn (reverted)
```

The revert window closes after 5 seconds or if you type something else. Later,
select the corrected word and press the hotkey — same effect.

### Adaptive Learning

Bzz learns from the manual-convert hotkey (default `f18`):

- Flip the same untouched word manually **3 times** (e.g. `агяя` → `fuzz`) —
  it becomes a personal rule and converts automatically from then on.
- Flip an auto-converted word **back 3 times** (bare hotkey right after the
  correction, or select `fuzz` + hotkey → `агяя`) — the rule is dropped and the
  word is added to exceptions.

Safeguards against accidental rules: only letters-only, single-script words of
2+ characters where source and result are different scripts qualify (so
punctuation flips like `Ж` → `:`, URLs, identifiers, and abbreviations never
learn); mashing the hotkey within a minute counts as one signal; an immediate
flip-back cancels the signal instead of feeding the opposite counter.

Manage from the CLI:

```bash
bzz -list-learned all        # rules and candidates with counters
bzz -forget-learned <word>   # drop one rule/candidate
bzz -clear-learned           # drop everything learned
```

Set `learn: false` in config to disable, `learn_threshold` to change the repeat count.

### Spell Check

Cyrillic words that pass the layout check are also checked for spelling (Russian
only). A word is corrected at the word boundary when:

- the macOS system spell checker rejects it (so anything you have taught macOS
  via "Learn Spelling", and slang it already knows like `нравица`, is never touched);
- exactly one real word is **one edit** away — a missing, extra, wrong or swapped
  letter — or one candidate is clearly the most likely. Likelihood combines word
  frequency with an error model: a typical Russian slip (а/о, е/и, voiced/voiceless
  consonants, a doubled or missed double letter, swapped or neighbouring keys)
  beats a plain missed/extra letter, and a substitution nobody makes by accident
  (`зоказов` → `показов`) never wins. Inflected forms are recognised through
  their stem (`зоказов` → `заказов`, `тавары` → `товары`).

Examples: `колличество` → `количество`, `инжинер` → `инженер`, `растояние` →
`расстояние`, `сдесь` → `здесь`, `которрых` → `которых`, `чтото` → `что-то`.
Left alone: IT anglicisms and chat slang from `dicts/ru_extra.txt` in any
inflection (`коммитом`, `задеплоили`, `ресайз`, `кринж`), anglicisms with no
close neighbour (`поресерчить`), ALL CAPS, words shorter than 5 letters,
capitalization-only differences (`москва`), and anything with several
plausible fixes (`тоесть`).

Suggestions come from Bzz's own candidate search, not the system's (those are
unreliable: `превет` → `прервет`); the system only confirms that a candidate is
a real word. The check costs ~0.3 ms per correct word and adds nothing to the
binary. Apps in `excluded_apps` and words in exceptions are skipped.

**Revert & personal dictionary:** a bare hotkey press within 5 seconds flips the
fix back (same as for layout fixes). Revert the same word `learn_threshold`
(3) times and it goes to the global exceptions — your personal dictionary.
Backspacing a fix and retyping the original adds a per-app exception at once.
Manage with `-list-exceptions` / `-forget <word>`.

```bash
bzz -spell "колличество ресайз"   # print the decision for words without typing them
```

Set `spellcheck: false` in config or untick "Проверять орфографию" in the tray to disable.

### Pause/Resume

Click the tray icon to toggle:
- **🇷🇺 / 🇬🇧 Active** (flag of the current layout)
- **💤 Paused** (Bzz is disabled)

The tray menu also has *Switch layout* / *Context-aware* / *Spell check* toggles
and a *"Don't correct: <app>"* item for per-app exclusions. Or quit from there.

## Configuration

Edit `~/Library/Application Support/Bzz/config.yaml`:

```yaml
enabled: true                    # Enable/disable the app
primary_language: ru             # Primary language (ru or en)
min_word_length: 2               # Minimum word length to check
hotkey: f18                      # Manual conversion. On macOS use ctrl+option+shift+command for Hyper.
switch_layout: false             # true = also switch the macOS input source on a correction, auto or hotkey (Punto "switch" mode)
context_aware: true              # recent-word context + impossible-in-English combo detection (e.g. "ddj" → "вво")
learn: true                      # adaptive learning from manual hotkey flips (personal rules)
learn_threshold: 3               # repeats before a rule is added / removed
spellcheck: true                 # Russian spelling correction via the macOS system checker (see Spell Check)
excluded_apps:                   # Apps where Bzz is disabled (substring match on bundle id)
  - idea                         # Example: JetBrains IDEs
```

`switch_layout`, `context_aware` and `spellcheck` are also toggled from the tray settings, and
the tray's "Не исправлять: <app>" item adds/removes the frontmost app here.

`hotkey` sets the manual conversion shortcut. On macOS, use
`ctrl+option+shift+command` (or `hyper`) to convert a word or selection when
you release all four modifiers. You can press them by hand or send them from a
remapped keyboard key. Using another key with Hyper leaves that shortcut available.
A single key (`f18`) and shortcuts with a key (`cmd+shift+x`, `ctrl+space`) are
also supported. Restart Bzz after editing the hotkey in the configuration file.

## Architecture

### Core Components

- **Hook** (`hook_darwin.go`): CGEventTap intercepts keyboard events in real-time
- **Detector** (`detector.go`): Analyzes text to determine if layout switch occurred
- **Dictionary** (`dict.go`): 98K Russian words + Snowball stemmer for lemmatization
- **Replacer** (`replacer_darwin.go`): Sends backspace/character events to fix text
- **Tray** (`tray_darwin.go`): System menu bar integration for pause/resume
- **Buffer** (`buffer.go`): Accumulates characters to form words at phrase boundaries

### Detection Algorithm

1. **Script detection**: Identifies if text is Latin or Cyrillic
2. **Dictionary lookup**: Checks if the converted word exists in Russian dictionary
3. **Stem matching**: Uses Snowball stemmer for verb/noun variations
4. **Fuzzy matching**: For 6+ character words, finds corrections within 1 edit distance (Levenshtein)
5. **Context tracking**: Remembers recent language to avoid false positives
6. **Trailing punctuation**: Handles mixed QWERTY/Russian punctuation correctly

### Example Detection

```
Input:      "ghbdtn"
Convert:    "привет" (QWERTY → Russian keymap)
Lookup:     ✓ Found in dictionary
Result:     Correct to "привет"

Input:      "ghbdtna" (typo: extra 'a')
Convert:    "приветf" 
Fuzzy:      Within 1 edit of "приветф" or "привет"?
Result:     Correct to "привет"
```

## Building from Source

### macOS Binary

```bash
go build -ldflags="-s -w" -o Bzz .
```

### macOS App Bundle

```bash
make app      # Creates Bzz.app with icon
```

### macOS Installer (DMG)

```bash
make dmg      # Creates Bzz.dmg
```

### Windows Executable (Cross-compile from macOS)

Windows support requires MinGW on macOS:

```bash
brew install mingw-w64
make build-windows
```

Creates `Bzz.exe`.

### Release Artifacts

```bash
make release  # Builds both macOS .dmg and Windows .exe
```

## Testing

Run the test suite:

```bash
go test ./... -v
```

Key tests:
- `detect_test.go`: Dictionary lookup and fuzzy matching logic
- `shifted_test.go`: Shifted key handling (Caps Lock, numbers)
- `integration_test.go`: End-to-end behavior with buffer
- `spell_test.go`: Spelling decision logic on a fake checker; `spell_darwin_test.go` runs it against the real macOS checker

## Contributing

Bzz is open-source under the MIT license. Contributions welcome!

### Adding Support for Other Languages

1. Add a dictionary file to `dicts/<lang>_freq.txt` (one word per line)
2. Add stemmer support in `dict.go` if available
3. Update keymap in `keymap.go` for the target language
4. Test with `detect_test.go`

### Improving Russian Dictionary

The dictionary at `dicts/ru_freq.txt` is frequency-ranked. To improve:

- Submit PRs with additional common Russian words
- Include frequency data if available
- Test with real-world usage patterns

## Architecture Decisions

- **CGEventTap**: Chosen over Quartz Event Services for consistent, low-latency event interception
- **Snowball Stemmer**: Preferred over hand-written rules for Russian morphology
- **Active undo (5s window)**: Short enough to not interfere with typing, long enough for reflexive corrections
- **Exact EN match**: Prevents "if", "the", "and" from being corrected when typed on Russian layout
- **Lightweight dictionary**: Embedded (no network calls), fast in-memory lookup with 98K words covering 99% of common Russian

## Open Core Model

Bzz core is free under the MIT License — forever. This includes auto-correction,
fuzzy matching, hotkey revert with adaptive learning, manual selection
conversion, tray icon, LaunchAgent auto-start, and per-app exclusions via
config.yaml. None of these will ever move to a paid tier.

**Bzz Pro (v0.4, planned Q3 2026)** — one-time 490 ₽ purchase, lifetime:

1. **Custom Dictionary** — add your own terms, client names, professional jargon
   the auto-corrector should respect
2. **Additional layouts** — Ukrainian, Kazakh, Belarusian, German, French
   (one included in Pro, others +200 ₽ upgrade)
3. **Per-app exception UI** — graphical management of the learned rules and exceptions

See [marketing/PRO_FEATURES.md](marketing/PRO_FEATURES.md) for the canonical
list and rationale. Pro will be sold through a Telegram bot with offline
Ed25519-signed license files — no servers, no telemetry, no recurring charges.

Until Pro ships, you can support development via Boosty / GitHub Sponsors
(TBA) — supporters do not get extra features (so we stay honest about
what Pro will be).

## Privacy

Bzz processes keystrokes locally only. There is no HTTP client in the
binary — `grep -rE "net/http|net.Dial" *.go` returns nothing. Read the
full [Privacy Policy](https://zlopixatel.github.io/bzz/privacy.html).

## Troubleshooting

### "Bzz cannot be opened" (Gatekeeper)

```bash
xattr -d com.apple.quarantine /Applications/Bzz.app
open /Applications/Bzz.app
```

Or: Right-click Bzz.app → Open Anyway

### Accessibility permission not working

1. Go to **System Settings → Privacy & Security → Accessibility**
2. Remove Bzz if listed
3. Restart Bzz — it will re-request permission
4. Grant access and restart

### Corrections not happening

- Check the tray icon (is it ⚡ or 💤)?
- Verify Accessibility permission is granted
- Check system logs: `log stream | grep Bzz`
- Ensure your keyboard layout is set to Russian (Cmd+Space to switch)

### Performance or crashes

- Check `~/Library/Application Support/Bzz/config.yaml` for typos
- Try resetting config: Delete the file and restart (defaults will be recreated)
- Report issues with system details at [GitHub Issues](https://github.com/scorpionishe/bzz/issues)

## License

MIT License — see [LICENSE](LICENSE) for details.

Copyright © 2026 Roman Kovalev

## Competitors

- **Caramba Switcher**: Closed-source, subscription model ($29.99/year)
- **Punto Switcher**: Legacy Windows-first design, limited macOS support
- **Bzz**: Free, open-source, macOS-native

---

## Русский / Russian

### О проекте

**Bzz** — автоматический переключатель раскладки клавиатуры для macOS. Типите "ghbdtn" вместо "привет"? Bzz исправит это прямо при вводе.

### Отличия этого форка

Этот форк ([scorpionishe/bzz](https://github.com/scorpionishe/bzz)) делает Bzz **нейтральным к раскладке** и укрепляет ручной хоткей:

- **Не переключает системную раскладку.** В апстриме после каждой коррекции активный язык ввода щёлкался «на следующий», из-за чего раскладка «гуляла» по смешанной фразе и ломалась при >2 источниках (например ABC + Russian + Character Viewer) — попадала не туда и портила каждое второе слово. Здесь Bzz правит только *текст* на месте (и в авто-коррекции, и в ручном `Cmd+Shift+X`), а раскладку не трогает — как классический Punto. Печатаешь в одной раскладке, Bzz просто чинит слова.
- **Укреплён `Cmd+Shift+X`.** Сбрасывает залипшие модификаторы до и после конвертации: *синтетический* хоткей (например переназначенный с Caps Lock через Karabiner) больше не «протекает» `Shift`'ом во внутренний `Cmd+C` (ошибка «no selection detected») и не оставляет зажатым `Cmd` (из-за чего следующий пробел превращался в `Cmd+Space`/Spotlight). Плюс очищает буфер авто-коррекции при срабатывании, чтобы пробел после не сработал по устаревшим буквам и не давал двойную конвертацию (`привет` → `привета`).
- **Настраиваемый хоткей** (`hotkey:` в конфиге) и умная хвостовая пунктуация. Хоткей ручной конвертации — любое комбо или одиночная клавиша вроде `f18`; тап Caps Lock на `f18` полностью убирает протечки буквы `x`/модификаторов. Хвостовой знак, совпадающий с русской буквой (`. = ю`, `, = б`), остаётся пунктуацией, когда слово в остальном валидно — `ltkf,` → `дела,`, `gtxfnf.` → `печатаю`, `ghbdtn.` → `привет` — и в авто, и в ручном пути.

#### Новое в v0.8.4

- **Новая иконка приложения.** Белая надпись `bzz` на плитке с сине-фиолетовым градиентом; по-прежнему генерируется как векторная графика при сборке (`scripts/gen_icon.py`), поэтому чёткая на любом размере.

#### Новое в v0.8.3

- **Орфография видит слова с прилипшим знаком препинания.** `превет,` `превет.` `превет!` не проверялись вовсе: клавиши запятой и точки совпадают с русскими буквами и остаются внутри слова в буфере, `!`/`?` приклеиваются к нему. Теперь знак отделяется для проверки и набирается заново вместе с исправлением (`превет,` → `привет,`), и на пробеле, и на Enter.

#### Новое в v0.8.2

- **Орфография перестала "исправлять" правильные слова.** На выборке текстов автора 83% автозамен были ложными: словоформы, которых нет в словаре macOS (`трафика` → `трафик`, `виртуальной` → `виртуально`), имена (`Димке` → `Диске`), англицизмы (`бакет` → `пакет`). Слово, чью лемму система принимает, больше не правится добавлением или удалением буквы, формы имён с большой буквы не трогаются, наречия на `-нно`/`-но` и `ё` никогда не "исправляются", а `dicts/ru_extra.txt` пополнен ~110 IT-терминами. Имена собственные стали кандидатами (`Масква` → `Москва`, `Рассия` → `Россия`), а коллизии коротких основ не выбирают несуществующее слово (`фразо` → `фраза`, `потак` → `поток`). Ложных автозамен на выборке стало 35 вместо 239, настоящие опечатки исправляются по-прежнему.
- **Enter сохраняет модификаторы.** Shift+Enter / Option+Enter после исправленного слова пересылаются как нажаты, так что Shift+Enter в Telegram или Slack остаётся переносом строки; Enter перехватывается только при найденной правке.
- **Граничный символ переживает исправление.** `превет-пока` сохраняет дефис, `(превет)` скобку: символ, завершивший слово, набирается заново вместо пробела, и для орфографии, и для раскладки.

#### Новое в v0.8.1

- **Орфография видит словоформы и взвешивает тип ошибки.** `зоказов` → `заказов`, `тавары` → `товары`, `которрых` → `которых` не исправлялись, потому что частотный словарь знает только леммы; теперь кандидаты узнаются по основе, ранжируются моделью ошибок (описка против опечатки), а IT-англицизмы и чатовый сленг (`dicts/ru_extra.txt`) не трогаются ни в какой форме.

#### Новое в v0.8

- **Проверка орфографии** ([#21](https://github.com/scorpionishe/bzz/issues/21)). Русские слова, которые детектор раскладки не тронул, проверяются на орфографию: `колличество` → `количество`, `инжинер` → `инженер`, `сдесь` → `здесь`. Исправляются только почти наверняка ошибочные слова: одна правка, единственный уверенный кандидат; остальное (англицизмы вроде `ресайз`, сленг вроде `нравица`) не трогается. Работает на системной проверке macOS, словарь в бинарник не добавлен. Тумблер в трее ("Проверять орфографию") или `spellcheck:` в конфиге; откат хоткеем, 3 отката = личный словарь. См. [Проверка орфографии](#проверка-орфографии).

#### Новое в v0.7.2

- **`ЮЮ` → `>>`.** Оператор `>>`, набранный с не переключённой русской раскладкой, приходит как `ЮЮ` (Shift+`.` там даёт `Ю`) — теперь конвертируется в `>>`. Только в верхнем регистре; `юю` не трогается.

#### Новое в v0.7.1

- **Точки в аббревиатурах на русской раскладке.** `т.д.`, набранное в русской раскладке, превращается в `тюдю` (клавиша `.` там даёт `ю`) — теперь конвертируется в `т.д.`, как и `n.l.` из QWERTY.

#### Новое в v0.7

- **Режим обучения** ([#1](https://github.com/scorpionishe/bzz/issues/1)). Bzz учит персональные правила по ручным конвертациям хоткеем: 3 флипа одного нетронутого слова → дальше конвертируется автоматически; 3 отката автозамены → правило снимается, слово в исключения. Защиты от ложных правил (только буквы одного скрипта, дедуп-окно, мгновенный флип обратно аннулирует сигнал). Хранится в `learned.json`; управление — `learn`/`learn_threshold` в конфиге и CLI `-list-learned` / `-forget-learned` / `-clear-learned`.
- **Откат по хоткею вместо Cmd+Z.** Голое нажатие хоткея (ничего не набирается, ничего не выделено) в течение 5 секунд после коррекции откатывает её. Cmd+Z больше не перехватывается — остаётся системной отменой приложения.

#### Новое в v0.4

- **Клавиши-шорткаты больше не засоряют буфер слова.** Паразитный `c`/`v` от `Cmd+C`/`Cmd+V` зависал в буфере и «исправлялся» на следующей границе — вставляешь значение в поле переименования, жмёшь Enter, и оно превращалось в `с`. Теперь любое нажатие с зажатым `Cmd`/`Ctrl` чистит буфер и проходит насквозь.
- **Справочник аббревиатур.** Русские сокращения, набранные на QWERTY, конвертятся с сохранением точек: `n.l.` → `т.д.` (плюс `т.п. т.е. т.к. др. пр.`). Обрабатывается до эвристики «URL/две точки», и в пробельном, и в Enter-пути.
- **Контекстное определение** (`context_aware`, по умолчанию вкл). Язык предыдущих слов + проверка «невозможных для английского» триграмм (с гейтом на плаусибельность русского) ловит короткие фрагменты не из словаря — например `ddj` → `вво`.
- **Режим смены раскладки** (`switch_layout`, по умолчанию выкл). Когда включён, коррекция ещё и переключает системную раскладку (как классический Punto), целясь в нужную напрямую вместо старого багового цикла. Выкл = нейтрально к раскладке (дефолт).
- **Флаг-иконка в трее + подменю настроек.** Значок в менюбаре показывает активную раскладку (🇷🇺 / 🇬🇧, 💤 на паузе) и обновляется вживую. В меню — тумблеры «Менять раскладку» / «Учитывать контекст» и пункт «Не исправлять: <app>» для добавления/удаления текущего приложения в `excluded_apps`.

История коммитов форка — в ветке `main`. Сборка подписана ad-hoc (без нотаризации) — шаг с Gatekeeper/карантином см. в установке.

### Возможности

- **Автоматическое исправление**: Обнаруживает ошибку раскладки и исправляет на лету
- **Словарь из 98K слов**: С лемматизацией Snowball для точного обнаружения
- **Нечёткий поиск**: Находит опечатки в расстоянии Левенштейна до 1
- **Контекстное определение**: контекст предыдущих слов + невозможные для английского сочетания (`ddj` → `вво`)
- **Аббревиатуры**: `n.l.` → `т.д.` и другие, с сохранением точек; а также `тюдю` → `т.д.` (точки, набранные в русской раскладке) и `ЮЮ` → `>>` (только в верхнем регистре)
- **Проверка орфографии**: исправляет почти наверняка ошибочные русские слова (`колличество` → `количество`) через системную проверку macOS; неоднозначные слова и англицизмы не трогает
- **Откат за 5 секунд**: нажатие хоткея без выделения переворачивает последнюю коррекцию обратно
- **Режим обучения**: 3 ручных флипа слова → персональное правило автоконвертации; 3 отката → исключение (`learned.json`)
- **Режим смены раскладки** (опц.): переключать системную раскладку при коррекции (`switch_layout`) или оставаться нейтральным (дефолт)
- **Флаг-иконка в трее**: показывает активную раскладку (🇷🇺 / 🇬🇧, 💤 на паузе); тумблеры и исключения-приложения — в меню трея
- **Автозапуск**: Запускается при входе в систему

### Установка

#### Готовый бинарник

1. Скачайте последний `.dmg` с [Releases](https://github.com/scorpionishe/bzz/releases) (universal — Apple Silicon + Intel)
2. Откройте DMG и перетащите **Bzz** в Applications
3. **Снимите карантин Gatekeeper** (сборка ad-hoc, не нотаризована — шаг обязателен один раз):
   ```bash
   xattr -dr com.apple.quarantine /Applications/Bzz.app
   ```
   Или через GUI: **System Settings → Privacy & Security** → строка «Bzz заблокирован…» → **Open Anyway**.
4. Запустите Bzz и выдайте доступ в **System Settings → Privacy & Security → Accessibility** (добавьте `/Applications/Bzz.app` через `+`, если его нет в списке), затем перезапустите.

#### Сборка из исходников

```bash
git clone https://github.com/scorpionishe/bzz.git
cd bzz
make app             # Создаёт Bzz.app
make install         # Копирует в ~/Applications/
make dmg-universal   # Universal (arm64 + Intel) DMG для распространения
```

### Использование

#### Автоматическое исправление

Просто пишите. Bzz следит за ошибками раскладки:

```
Печатаете: ghbdtn [Space]     → Исправляет на: привет
Печатаете: Lfvecz, [Enter]    → Исправляет на: Привет, [отправляет]
```

Исправляет когда:
- Нажимаете Space, Enter или пунктуацию (. , ! ? ; : ' ")
- Слово есть в русском словаре
- Или в одной опечатке от русского слова (6+ букв)

#### Откат

Хоткей ручной конвертации (по умолчанию `f18`) без выделения в течение
**5 секунд** после исправления откатывает его (Cmd+Z не перехватывается —
остаётся системной отменой приложения):

```
ghbdtn [Space] → привет
[f18]          → ghbdtn (откачено)
```

Окно отката закрывается через 5 секунд или при наборе текста. Позже — выделить
исправленное слово и нажать хоткей, эффект тот же.

#### Режим обучения

Bzz учится на ручных конвертациях хоткеем (по умолчанию `f18`):

- Перевернули одно и то же нетронутое слово вручную **3 раза** (например,
  `агяя` → `fuzz`) — оно становится персональным правилом и дальше
  конвертируется автоматически.
- Перевернули автозамену **обратно 3 раза** (хоткей сразу после исправления
  или выделить `fuzz` + хоткей → `агяя`) — правило снимается, слово уходит
  в исключения.

Защита от ложных правил: учатся только слова из 2+ букв одного скрипта, где
источник и результат — разные скрипты (флипы в пунктуацию вроде `Ж` → `:`,
URL, идентификаторы и аббревиатуры не учатся); серия нажатий хоткея в течение
минуты считается одним повтором; мгновенный флип обратно отменяет сигнал.

Управление из CLI:

```bash
bzz -list-learned all        # правила и кандидаты со счётчиками
bzz -forget-learned <слово>  # убрать одно правило/кандидата
bzz -clear-learned           # очистить всё выученное
```

В конфиге: `learn: false` — выключить, `learn_threshold` — число повторов.

#### Проверка орфографии

Кириллические слова, прошедшие проверку раскладки, проверяются и на орфографию
(только русский). Слово исправляется на границе слова, когда:

- системная проверка macOS считает его ошибочным (значит всё, что вы добавили
  в macOS через "Запомнить правописание", и известный ей сленг вроде `нравица`
  никогда не трогаются);
- ровно одно настоящее слово находится в **одной правке**: пропущенная, лишняя,
  не та или переставленная буква; либо один кандидат явно вероятнее остальных.
  Вероятность складывается из частотности слова и модели ошибок: типичная
  русская описка (а/о, е/и, звонкий/глухой согласный, удвоенная или пропущенная
  двойная буква, перестановка, соседняя клавиша) весит больше простой
  пропущенной/лишней буквы, а замена, которую никто не делает случайно
  (`зоказов` → `показов`), не побеждает никогда. Словоформы узнаются по основе
  (`зоказов` → `заказов`, `тавары` → `товары`).

Примеры: `колличество` → `количество`, `инжинер` → `инженер`, `растояние` →
`расстояние`, `сдесь` → `здесь`, `которрых` → `которых`, `чтото` → `что-то`.
Не трогаются: IT-англицизмы и чатовый сленг из `dicts/ru_extra.txt` в любой
форме (`коммитом`, `задеплоили`, `ресайз`, `кринж`), англицизмы без близкого
соседа (`поресерчить`), КАПС, слова короче 5 букв, отличия только в регистре
(`москва`) и всё, у чего несколько правдоподобных исправлений (`тоесть`).

Кандидатов подбирает сам Bzz, а не система (её подсказки ненадёжны: `превет` →
`прервет`); система только подтверждает, что кандидат существует. Проверка
стоит ~0.3 мс на правильное слово и ничего не добавляет к бинарнику.
Приложения из `excluded_apps` и слова из исключений пропускаются.

**Откат и личный словарь:** голое нажатие хоткея в течение 5 секунд возвращает
слово как было (как и для раскладки). Откатили одно и то же слово
`learn_threshold` (3) раза — оно уходит в глобальные исключения, то есть в
личный словарь. Backspace-перенабор оригинала добавляет исключение по
приложению сразу. Управление: `-list-exceptions` / `-forget <слово>`.

```bash
bzz -spell "колличество ресайз"   # решение по словам без набора
```

Выключить: `spellcheck: false` в конфиге или снять галочку "Проверять орфографию" в трее.

#### Пауза/возобновление

Клик на иконку в трее:
- **🇷🇺 / 🇬🇧 Активно** (флаг текущей раскладки)
- **💤 Пауза** (отключено)

В меню трея также тумблеры «Менять раскладку» / «Учитывать контекст» /
«Проверять орфографию» и пункт «Не исправлять: <app>» для исключений по приложениям.

### Конфигурация

Отредактируйте `~/Library/Application Support/Bzz/config.yaml`:

```yaml
enabled: true              # Включено/отключено
primary_language: ru       # Основной язык (ru или en)
min_word_length: 2         # Минимальная длина слова
hotkey: f18                # Ручная конвертация. Для Hyper в macOS укажи ctrl+option+shift+command.
switch_layout: false       # true = переключать системную раскладку при коррекции, авто и хоткеем (режим Punto "switch")
context_aware: true        # контекст предыдущих слов + невозможные для английского сочетания ("ddj" → "вво")
learn: true                # режим обучения на ручных конвертациях (персональные правила)
learn_threshold: 3         # число повторов для добавления/снятия правила
spellcheck: true           # проверка орфографии через системную проверку macOS (см. "Проверка орфографии")
excluded_apps:             # Приложения, где отключено (по подстроке в bundle id)
  - idea                   # Пример: JetBrains IDEs
```

Иконка в трее показывает флаг активной раскладки (🇷🇺 / 🇬🇧), 💤 на паузе.
В меню трея — тумблеры "Менять раскладку" / "Учитывать контекст" / "Проверять орфографию" и пункт
"Не исправлять: <приложение>" для быстрого добавления текущего приложения в
исключения. Справочник аббревиатур конвертит, например, `n.l.` → `т.д.`.

`hotkey` задаёт сочетание для ручной конвертации. В macOS можно указать
`ctrl+option+shift+command` или `hyper`. Нажми четыре модификатора и отпусти их,
чтобы исправить текущее слово или выделение. Сочетание работает при нажатии
вручную и при отправке одной переназначенной клавишей. Если вместе с Hyper
нажать другую клавишу, сработает её обычный шорткат. Поддерживаются также
`f18`, `cmd+shift+x` и `ctrl+space`. После правки хоткея в файле перезапусти Bzz.

### Проблемы и решения

**"Bzz cannot be opened":**

```bash
xattr -d com.apple.quarantine /Applications/Bzz.app
```

**Нет разрешения на доступ:**

1. **System Settings → Privacy & Security → Accessibility**
2. Удалите Bzz из списка
3. Перезапустите Bzz и снова разрешите доступ

**Исправления не работают:**

- Проверьте иконку в трее (⚡ или 💤?)
- Убедитесь, что раскладка установлена на Русский
- Посмотрите логи: `log stream | grep Bzz`

### Лицензия

MIT — см. [LICENSE](LICENSE)

© 2026 Roman Kovalev
