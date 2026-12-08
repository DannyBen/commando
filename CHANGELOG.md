Changelog
========================================

v0.8.1 - 2026-12-08
----------------------------------------

- Fix possible blank folder icon [`e190c34`](https://github.com/dannyben/commando/commit/e190c34)
- Auto-disable git integration when git.exe is not found [`f2797d0`](https://github.com/dannyben/commando/commit/f2797d0)
- Improve sound replacement with a release envelope [`1179472`](https://github.com/dannyben/commando/commit/1179472)
- Simplify sound conflict resolution [`4ba3c33`](https://github.com/dannyben/commando/commit/4ba3c33)
- Improve fuzzy folder search by ranking full paths [`7218493`](https://github.com/dannyben/commando/commit/7218493)
- Paste plain text as new text files [`30631c8`](https://github.com/dannyben/commando/commit/30631c8)
- Compare [`v0.8.0..v0.8.1`](https://github.com/dannyben/commando/compare/v0.8.0..v0.8.1)


v0.8.0 - 2026-11-13
----------------------------------------

- Settings > Programs > Actions > New from context menu [`dcd0a0e`](https://github.com/dannyben/commando/commit/dcd0a0e)
- Normalize Entry commands as Actions [`d6f5b8e`](https://github.com/dannyben/commando/commit/d6f5b8e)
- Improve command palette width [`0069e01`](https://github.com/dannyben/commando/commit/0069e01)
- Commands wrap in narrow window [`3afefe3`](https://github.com/dannyben/commando/commit/3afefe3)
- Semicolon to open Actions menu [`0720414`](https://github.com/dannyben/commando/commit/0720414)
- Refactor sound handling to avoid overlaps [`55d8f0e`](https://github.com/dannyben/commando/commit/55d8f0e)
- Add git integration [`473ccfa`](https://github.com/dannyben/commando/commit/473ccfa)
- Auto-refresh git status [`77dac2d`](https://github.com/dannyben/commando/commit/77dac2d)
- Show more colors in theme previews [`fb91434`](https://github.com/dannyben/commando/commit/fb91434)
- Match commands by shortcut in command palette [`48c4ee9`](https://github.com/dannyben/commando/commit/48c4ee9)
- Compare [`v0.7.7..v0.8.0`](https://github.com/dannyben/commando/compare/v0.7.7..v0.8.0)


v0.7.7 - 2026-11-12
----------------------------------------

- Paste URL to create a shortcut [`b3935c3`](https://github.com/dannyben/commando/commit/b3935c3)
- Enter a folder even when there are marked files [`82ddd8a`](https://github.com/dannyben/commando/commit/82ddd8a)
- Fix keyboard focus after double-clicking entries [`1f938b6`](https://github.com/dannyben/commando/commit/1f938b6)
- Clear the list filter before Backspace navigates to the parent folder [`5b02704`](https://github.com/dannyben/commando/commit/5b02704)
- Settings > Programs > Actions [`de0754b`](https://github.com/dannyben/commando/commit/de0754b)
- Compare [`v0.7.6..v0.7.7`](https://github.com/dannyben/commando/compare/v0.7.6..v0.7.7)


v0.7.6 - 2026-11-04
----------------------------------------

- End behaves like tab in location autocomplete [`f6f4983`](https://github.com/dannyben/commando/commit/f6f4983)
- Fix overlapping sound on confirmations [`90a79ad`](https://github.com/dannyben/commando/commit/90a79ad)
- Settings > Programs > Compare [`df093c6`](https://github.com/dannyben/commando/commit/df093c6)
- Align floaters with filename [`a6428e5`](https://github.com/dannyben/commando/commit/a6428e5)
- Compare [`v0.7.5..v0.7.6`](https://github.com/dannyben/commando/compare/v0.7.5..v0.7.6)


v0.7.5 - 2026-10-31
----------------------------------------

- Add history fuzzy jump [`6aec4e9`](https://github.com/dannyben/commando/commit/6aec4e9)
- Fix drive letters being trimmedon narrow view [`15f7ec5`](https://github.com/dannyben/commando/commit/15f7ec5)
- Fix unwanted selection marks when copying/moving files [`49e0831`](https://github.com/dannyben/commando/commit/49e0831)
- @Interface > History [`a17f529`](https://github.com/dannyben/commando/commit/a17f529)
- @Theme > Acrive header/footer [`6c563cb`](https://github.com/dannyben/commando/commit/6c563cb)
- Compare [`v0.7.4..v0.7.5`](https://github.com/dannyben/commando/compare/v0.7.4..v0.7.5)


v0.7.4 - 2026-10-28
----------------------------------------

- Remove marks when creating a new file/folder [`2cb21ec`](https://github.com/dannyben/commando/commit/2cb21ec)
- Ctrl+Shift+C to copy filenames [`81b0cfa`](https://github.com/dannyben/commando/commit/81b0cfa)
- Add bindings to resize window [`0d3d2d5`](https://github.com/dannyben/commando/commit/0d3d2d5)
- Show timestamps as timeago (configurable) [`7b841c2`](https://github.com/dannyben/commando/commit/7b841c2)
- Add search [`7b4baac`](https://github.com/dannyben/commando/commit/7b4baac)
- Compare [`v0.7.3..v0.7.4`](https://github.com/dannyben/commando/compare/v0.7.3..v0.7.4)


v0.7.3 - 2026-10-26
----------------------------------------

- @Interface > Type to select [`304f330`](https://github.com/dannyben/commando/commit/304f330)
- Revert USS back to internal synth functions via Oto [`0823ef9`](https://github.com/dannyben/commando/commit/0823ef9)
- Separate click sound from tick sound [`75ed482`](https://github.com/dannyben/commando/commit/75ed482)
- Compare [`v0.7.2..v0.7.3`](https://github.com/dannyben/commando/compare/v0.7.2..v0.7.3)


v0.7.2 - 2026-10-25
----------------------------------------

- Integrate UI Sound System [`9b95763`](https://github.com/dannyben/commando/commit/9b95763)
- Update some sounds with USS [`5e547f7`](https://github.com/dannyben/commando/commit/5e547f7)
- Migrate all sounds to USS [`0d69eac`](https://github.com/dannyben/commando/commit/0d69eac)
- Remove legacy sound player [`96a0458`](https://github.com/dannyben/commando/commit/96a0458)
- Switch to USS audio stream [`0fcee5a`](https://github.com/dannyben/commando/commit/0fcee5a)
-  Replace custom audio playback with Oto streaming from US [`86e99f3`](https://github.com/dannyben/commando/commit/86e99f3)
- Select the new file on paste [`3827278`](https://github.com/dannyben/commando/commit/3827278)
- Fix opens for files with non-open verbs [`5db97fb`](https://github.com/dannyben/commando/commit/5db97fb)
- Reduce Open/Close sound occurrences [`21cbbee`](https://github.com/dannyben/commando/commit/21cbbee)
- Open multiple files when marked [`820b3e2`](https://github.com/dannyben/commando/commit/820b3e2)
- Compare [`v0.7.1..v0.7.2`](https://github.com/dannyben/commando/compare/v0.7.1..v0.7.2)


v0.7.1 - 2026-10-23
----------------------------------------

- Fix location bar sound overlap [`69987f0`](https://github.com/dannyben/commando/commit/69987f0)
- Fix minor audio overlaps and folder icon cache [`564d4dc`](https://github.com/dannyben/commando/commit/564d4dc)
- Compare [`v0.7.0..v0.7.1`](https://github.com/dannyben/commando/compare/v0.7.0..v0.7.1)


v0.7.0 - 2026-10-21
----------------------------------------

- Show version in help footer [`2d51568`](https://github.com/dannyben/commando/commit/2d51568)
- Fix backspace in type-to-select [`37fe796`](https://github.com/dannyben/commando/commit/37fe796)
- Remove Arm Drag [`9d4940c`](https://github.com/dannyben/commando/commit/9d4940c)
- Mark copied/moved files [`da2ea85`](https://github.com/dannyben/commando/commit/da2ea85)
- Improve notification colors recipe in theme generator [`94e9651`](https://github.com/dannyben/commando/commit/94e9651)
- Improve hue dynamics of text in white theme generator [`cd1e160`](https://github.com/dannyben/commando/commit/cd1e160)
- Settings > Interface > Sound/Animations [`0c40875`](https://github.com/dannyben/commando/commit/0c40875)
- Hide meta information on rename [`ae93bb8`](https://github.com/dannyben/commando/commit/ae93bb8)
- Force min window size of 100x100 [`baa586f`](https://github.com/dannyben/commando/commit/baa586f)
- Paste from Explorer archives [`b57f4cf`](https://github.com/dannyben/commando/commit/b57f4cf)
- Fix right click on multiple marked entries [`a1828a3`](https://github.com/dannyben/commando/commit/a1828a3)
- Unpack tar.gz, tgz, tar [`4a46a4d`](https://github.com/dannyben/commando/commit/4a46a4d)
- Metadata in footer [`c2aaf7b`](https://github.com/dannyben/commando/commit/c2aaf7b)
- Entry > Calculate size [`f6e3840`](https://github.com/dannyben/commando/commit/f6e3840)
- Cache folder sizes for 1 hour [`ce74c3c`](https://github.com/dannyben/commando/commit/ce74c3c)
- Home: Show free/used/total drive size [`a105fd1`](https://github.com/dannyben/commando/commit/a105fd1)
- Panel > Follow me [`081c6ec`](https://github.com/dannyben/commando/commit/081c6ec)
- Change notification style [`42b3e3e`](https://github.com/dannyben/commando/commit/42b3e3e)
- Normalize sound pipeline [`fd25ee1`](https://github.com/dannyben/commando/commit/fd25ee1)
- Compare [`v0.6.3..v0.7.0`](https://github.com/dannyben/commando/compare/v0.6.3..v0.7.0)


v0.6.3 - 2026-10-20
----------------------------------------

- Multi rename with expressions [`9d268c6`](https://github.com/dannyben/commando/commit/9d268c6)
- Example inserter for multi-rename expression [`af77471`](https://github.com/dannyben/commando/commit/af77471)
- Update multi rename examples [`b575ff5`](https://github.com/dannyben/commando/commit/b575ff5)
- Fix footer premature ellipsis [`7183443`](https://github.com/dannyben/commando/commit/7183443)
- Compare [`v0.6.2..v0.6.3`](https://github.com/dannyben/commando/compare/v0.6.2..v0.6.3)


v0.6.2 - 2026-10-20
----------------------------------------

- Right click on empty space open Windows menu [`133ac7d`](https://github.com/dannyben/commando/commit/133ac7d)
- Disable location bar scrolling when palette is open [`4b5e0d4`](https://github.com/dannyben/commando/commit/4b5e0d4)
- Show ellipsis on commands that need further input [`5d67f5d`](https://github.com/dannyben/commando/commit/5d67f5d)
- Up/Down selects the next match during type-to-select [`5be501b`](https://github.com/dannyben/commando/commit/5be501b)
- Add references to related @settings in tips [`45a0df8`](https://github.com/dannyben/commando/commit/45a0df8)
- Favorites [`492ef99`](https://github.com/dannyben/commando/commit/492ef99)
- Delete/rename/copy favorites [`89802fc`](https://github.com/dannyben/commando/commit/89802fc)
- Autocomplete favorites in location bar [`e3531e4`](https://github.com/dannyben/commando/commit/e3531e4)
- Remove meta column from home screen [`6e0009d`](https://github.com/dannyben/commando/commit/6e0009d)
- Add sound to panel resizing [`97ed172`](https://github.com/dannyben/commando/commit/97ed172)
- Fix default key binding overrides saved in user settings [`78b1570`](https://github.com/dannyben/commando/commit/78b1570)
- Compare [`v0.6.1..v0.6.2`](https://github.com/dannyben/commando/compare/v0.6.1..v0.6.2)


v0.6.1 - 2026-10-20
----------------------------------------

- Help footer [`6350728`](https://github.com/dannyben/commando/commit/6350728)
- Add keyboard hints to some tips [`b3ab022`](https://github.com/dannyben/commando/commit/b3ab022)
- Add help for commands [`0792b16`](https://github.com/dannyben/commando/commit/0792b16)
- Add interaction tips [`6ef824b`](https://github.com/dannyben/commando/commit/6ef824b)
- Compare [`v0.6.0..v0.6.1`](https://github.com/dannyben/commando/compare/v0.6.0..v0.6.1)


v0.6.0 - 2026-10-19
----------------------------------------

- +/- to resize panels [`1318963`](https://github.com/dannyben/commando/commit/1318963)
- Shift+Home/End to select files [`cf84fd3`](https://github.com/dannyben/commando/commit/cf84fd3)
- Allow viewing zip files in panels [`39fcb5a`](https://github.com/dannyben/commando/commit/39fcb5a)
- Organize and normalize Theme settings [`3e880f1`](https://github.com/dannyben/commando/commit/3e880f1)
- Deletable files in ZIP files [`1f6200f`](https://github.com/dannyben/commando/commit/1f6200f)
- Rename in ZIP [`f3c8996`](https://github.com/dannyben/commando/commit/f3c8996)
- Copy into ZIP [`eade469`](https://github.com/dannyben/commando/commit/eade469)
- Open files in ZIP [`43cc874`](https://github.com/dannyben/commando/commit/43cc874)
- Copy files from ZIP [`282378b`](https://github.com/dannyben/commando/commit/282378b)
- Duplicate files in ZIP [`db5c47d`](https://github.com/dannyben/commando/commit/db5c47d)
- Move files in/out of ZIP [`dc43117`](https://github.com/dannyben/commando/commit/dc43117)
- Improve temp file cleanup [`3d5a5d5`](https://github.com/dannyben/commando/commit/3d5a5d5)
- Copy path from inside ZIP [`ea3dfe7`](https://github.com/dannyben/commando/commit/ea3dfe7)
- Entry > Pack to ZIP [`939db8f`](https://github.com/dannyben/commando/commit/939db8f)
- Entry > Unpack ZIP [`d60fe35`](https://github.com/dannyben/commando/commit/d60fe35)
- Allow showing drive properties [`df8c685`](https://github.com/dannyben/commando/commit/df8c685)
- Compare [`v0.5.0..v0.6.0`](https://github.com/dannyben/commando/compare/v0.5.0..v0.6.0)


v0.5.0 - 2026-10-18
----------------------------------------

- Notify on failed open [`fff069c`](https://github.com/dannyben/commando/commit/fff069c)
- Navigation > Drives [`46b18d4`](https://github.com/dannyben/commando/commit/46b18d4)
- Appearance > Icons [`fd2fd7e`](https://github.com/dannyben/commando/commit/fd2fd7e)
- Add icon recoloring setting [`d38ee15`](https://github.com/dannyben/commando/commit/d38ee15)
- Fix possible theme selector hang [`25896bf`](https://github.com/dannyben/commando/commit/25896bf)
- Apply color offsets to hidden and dot files [`bb8b9b7`](https://github.com/dannyben/commando/commit/bb8b9b7)
- Show icons in settings overlays and draft floats [`100259f`](https://github.com/dannyben/commando/commit/100259f)
- Preserve custom keybindings when new defaults conflict [`b9a103d`](https://github.com/dannyben/commando/commit/b9a103d)
- Feedback > Toggle sounds [`ba9dda3`](https://github.com/dannyben/commando/commit/ba9dda3)
- Add toggle commands for metadata and boolean settings [`4b26615`](https://github.com/dannyben/commando/commit/4b26615)
- Programs > Terminal here [`06520e0`](https://github.com/dannyben/commando/commit/06520e0)
- Application > Toggle full screen [`21feb0b`](https://github.com/dannyben/commando/commit/21feb0b)
- Entry > Properties [`393fa43`](https://github.com/dannyben/commando/commit/393fa43)
- Show confirmation modal for key reassignment [`a27e10f`](https://github.com/dannyben/commando/commit/a27e10f)
- Guards > Recycle/Delete confirmation [`0bfc233`](https://github.com/dannyben/commando/commit/0bfc233)
- Orange icon [`1b4a482`](https://github.com/dannyben/commando/commit/1b4a482)
- Fix deletion outcomes and footer notifications [`4b2faf7`](https://github.com/dannyben/commando/commit/4b2faf7)
- Debug > Trace mask [`138af64`](https://github.com/dannyben/commando/commit/138af64)
- Remember Current theme in Theme > Select [`c85a5e9`](https://github.com/dannyben/commando/commit/c85a5e9)
- Internal mouse control surface [`7feb3c5`](https://github.com/dannyben/commando/commit/7feb3c5)
- Add mouse over and click shading [`2dc7337`](https://github.com/dannyben/commando/commit/2dc7337)
- Fix key reassign button on Alt+Enter assignment [`4e50fc0`](https://github.com/dannyben/commando/commit/4e50fc0)
- Show native retry dialog on locked deletions [`e05ff88`](https://github.com/dannyben/commando/commit/e05ff88)
- Double click to open entries [`8500c98`](https://github.com/dannyben/commando/commit/8500c98)
- Clickable settings buttons [`be6fe53`](https://github.com/dannyben/commando/commit/be6fe53)
- Steppers respond to click and mouse wheel [`ac5ef79`](https://github.com/dannyben/commando/commit/ac5ef79)
- Double click a command palette action executes [`13e8dae`](https://github.com/dannyben/commando/commit/13e8dae)
- Click on empty panel area selects the panel [`ea7011a`](https://github.com/dannyben/commando/commit/ea7011a)
- Double click location bar to edit [`9f5e452`](https://github.com/dannyben/commando/commit/9f5e452)
- Add Empty folder marker to empty panels [`3f44200`](https://github.com/dannyben/commando/commit/3f44200)
- Icon for parent entry [`954613f`](https://github.com/dannyben/commando/commit/954613f)
- Entry > Paste shortcut [`897368b`](https://github.com/dannyben/commando/commit/897368b)
- Compare [`v0.4.0..v0.5.0`](https://github.com/dannyben/commando/compare/v0.4.0..v0.5.0)


v0.4.0 - 2026-10-17
----------------------------------------

- Appearance > Theme > Select [`be76f29`](https://github.com/dannyben/commando/commit/be76f29)
- Auto select theme on clean startup [`9c43f18`](https://github.com/dannyben/commando/commit/9c43f18)
- Reduce theme generator autocolor influence [`149cbfe`](https://github.com/dannyben/commando/commit/149cbfe)
- Improve preview for autocolor settings [`16feddd`](https://github.com/dannyben/commando/commit/16feddd)
- Update APCA thresholds for naturally dimmed items [`9b68183`](https://github.com/dannyben/commando/commit/9b68183)
- Appearance > Contrast guard [`ab214d8`](https://github.com/dannyben/commando/commit/ab214d8)
- Appearance > Theme > Save [`064f9b3`](https://github.com/dannyben/commando/commit/064f9b3)
- View > Metadata columns [`63ce56f`](https://github.com/dannyben/commando/commit/63ce56f)
- Sound profiles [`c5fd1cd`](https://github.com/dannyben/commando/commit/c5fd1cd)
- Home/End to navigate autocompelte steppers [`3941a95`](https://github.com/dannyben/commando/commit/3941a95)
- Fix sound and visual palette opening issues [`5c610a3`](https://github.com/dannyben/commando/commit/5c610a3)
- Fix focus steal [`c4e036a`](https://github.com/dannyben/commando/commit/c4e036a)
- Allow bold weight for dirs [`57fbd2b`](https://github.com/dannyben/commando/commit/57fbd2b)
- Autocomplete location bar [`fe55a49`](https://github.com/dannyben/commando/commit/fe55a49)
- Use []/{} to copy/move entries left/right [`66be102`](https://github.com/dannyben/commando/commit/66be102)
- Update icon [`b794580`](https://github.com/dannyben/commando/commit/b794580)
- View > Parent entry [`b7f28ca`](https://github.com/dannyben/commando/commit/b7f28ca)
- Ctrl+Left/Right on a file clones the panel also [`da091d0`](https://github.com/dannyben/commando/commit/da091d0)
- Ctrl+N/Ctrl+Shift+N now allow deep creation [`ea3efd8`](https://github.com/dannyben/commando/commit/ea3efd8)
- Compare [`v0.3.0..v0.4.0`](https://github.com/dannyben/commando/compare/v0.3.0..v0.4.0)


v0.3.0 - 2026-10-16
----------------------------------------

- Add preliminary settings model [`44b6b9b`](https://github.com/dannyben/commando/commit/44b6b9b)
- Reafacor settings as TOML [`c15a07f`](https://github.com/dannyben/commando/commit/c15a07f)
- Organize settings [`21ba1eb`](https://github.com/dannyben/commando/commit/21ba1eb)
- Allow choosing data location [`1d53a93`](https://github.com/dannyben/commando/commit/1d53a93)
- Expose settings in command palette [`4ed4e4b`](https://github.com/dannyben/commando/commit/4ed4e4b)
- File editors and edit command [`9011e9b`](https://github.com/dannyben/commando/commit/9011e9b)
- Allow disabling auto color [`980d5d6`](https://github.com/dannyben/commando/commit/980d5d6)
- Sound settings (on/off) [`ab2bc03`](https://github.com/dannyben/commando/commit/ab2bc03)
- Notification animation settings (on/off) [`e891f30`](https://github.com/dannyben/commando/commit/e891f30)
- Fix regression: Error on invalid Alt+D folder [`b7f810e`](https://github.com/dannyben/commando/commit/b7f810e)
- Avoid saving default settings in user file [`d6db084`](https://github.com/dannyben/commando/commit/d6db084)
- Folder .lnk files open in app [`66a5402`](https://github.com/dannyben/commando/commit/66a5402)
- Fix filtering commit sound [`ea49c12`](https://github.com/dannyben/commando/commit/ea49c12)
- Accept environment variables in location bar [`70ac5c1`](https://github.com/dannyben/commando/commit/70ac5c1)
- Additional autocolor settings [`18c70e2`](https://github.com/dannyben/commando/commit/18c70e2)
- Font settings [`4032526`](https://github.com/dannyben/commando/commit/4032526)
- Update gio to fix fallback glyphs [`9a3b787`](https://github.com/dannyben/commando/commit/9a3b787)
- Autocomplete font family [`566945a`](https://github.com/dannyben/commando/commit/566945a)
- Switch to Victor Mono as default font [`053e4b4`](https://github.com/dannyben/commando/commit/053e4b4)
- Fix Ctrl+Backspace in input fields [`a2a09f5`](https://github.com/dannyben/commando/commit/a2a09f5)
- Ctrl+Shift+C to copy paths [`152f3a2`](https://github.com/dannyben/commando/commit/152f3a2)
- Shift+Insert to paste [`e02a849`](https://github.com/dannyben/commando/commit/e02a849)
- Change autocolor from hue rotation to salted random [`df42b75`](https://github.com/dannyben/commando/commit/df42b75)
- Normalize padding values [`b346ca7`](https://github.com/dannyben/commando/commit/b346ca7)
- Settings > Appearance > Padding [`2b828e9`](https://github.com/dannyben/commando/commit/2b828e9)
- Change default padding [`27221f2`](https://github.com/dannyben/commando/commit/27221f2)
- Application > Open data folder [`baf90ec`](https://github.com/dannyben/commando/commit/baf90ec)
- Refactor command dispatch and model dual key bindings [`a3651fc`](https://github.com/dannyben/commando/commit/a3651fc)
- Allow overriding key bindings [`c6b45d4`](https://github.com/dannyben/commando/commit/c6b45d4)
- Ctrl+E to edit command palette shortcut [`3c23564`](https://github.com/dannyben/commando/commit/3c23564)
- Allow shortcut config for special keys [`013bae6`](https://github.com/dannyben/commando/commit/013bae6)
- Allow adding shortcuts to settings widgets [`62aefa7`](https://github.com/dannyben/commando/commit/62aefa7)
- Fix reset button sound [`599c5fc`](https://github.com/dannyben/commando/commit/599c5fc)
- Allow adding shortcuts to program rules [`bc14939`](https://github.com/dannyben/commando/commit/bc14939)
- Refactor sound map internals [`11c519d`](https://github.com/dannyben/commando/commit/11c519d)
- Alt+D accepts filenames [`63864e5`](https://github.com/dannyben/commando/commit/63864e5)
- Add theme settings [`814ff0c`](https://github.com/dannyben/commando/commit/814ff0c)
- Update color controls [`2d33b6d`](https://github.com/dannyben/commando/commit/2d33b6d)
- Add swatch to Hue control [`5485751`](https://github.com/dannyben/commando/commit/5485751)
- Remove selected file edge color [`5337868`](https://github.com/dannyben/commando/commit/5337868)
- Refactor theme editor [`f872445`](https://github.com/dannyben/commando/commit/f872445)
- Ctrl+Left/Right in stepper fields for larger steps [`f405a71`](https://github.com/dannyben/commando/commit/f405a71)
- Notify on opening Data Folder [`e5e022b`](https://github.com/dannyben/commando/commit/e5e022b)
- Add theme generator [`f7ee05a`](https://github.com/dannyben/commando/commit/f7ee05a)
- Implement APCA contrast for selected text [`86dca21`](https://github.com/dannyben/commando/commit/86dca21)
- Refactor theme generator controls [`801d2c7`](https://github.com/dannyben/commando/commit/801d2c7)
- Live theme generator preview [`e9d2931`](https://github.com/dannyben/commando/commit/e9d2931)
- Update theme generator values [`df7cd5d`](https://github.com/dannyben/commando/commit/df7cd5d)
- Refactor APCA contrast guard [`752043f`](https://github.com/dannyben/commando/commit/752043f)
- Show file selection in theme preview [`efd2c7e`](https://github.com/dannyben/commando/commit/efd2c7e)
- Allow different APCA target per UI component [`d9e6e5b`](https://github.com/dannyben/commando/commit/d9e6e5b)
- Implement APCA guard for text selection [`8b88b0f`](https://github.com/dannyben/commando/commit/8b88b0f)
- Support PgUp/PgDn/Home/End in input steppers [`327a342`](https://github.com/dannyben/commando/commit/327a342)
- Fix No Command Found padding [`8e3752c`](https://github.com/dannyben/commando/commit/8e3752c)
- Compare [`v0.2.0..v0.3.0`](https://github.com/dannyben/commando/compare/v0.2.0..v0.3.0)


v0.2.0 - 2026-10-13
----------------------------------------

- Add command palette [`aa42af4`](https://github.com/dannyben/commando/commit/aa42af4)
- Add message sounds [`712b226`](https://github.com/dannyben/commando/commit/712b226)
- Update message sounds [`f60f58b`](https://github.com/dannyben/commando/commit/f60f58b)
- Fix footer info on dir navigation [`614d2cf`](https://github.com/dannyben/commando/commit/614d2cf)
- Add ESC sound [`8ddfe60`](https://github.com/dannyben/commando/commit/8ddfe60)
- Handle gone dirs [`97711dc`](https://github.com/dannyben/commando/commit/97711dc)
- Fix premature filename ellipsis [`3401dce`](https://github.com/dannyben/commando/commit/3401dce)
- Detach file extension when extension meta is active [`ab57056`](https://github.com/dannyben/commando/commit/ab57056)
- Add formula based color per extension [`56f7941`](https://github.com/dannyben/commando/commit/56f7941)
- Ctrl+F3 to sort by metadata column [`7c0b328`](https://github.com/dannyben/commando/commit/7c0b328)
- Allow adding/removing panels [`61a8a08`](https://github.com/dannyben/commando/commit/61a8a08)
- Mention panel focus commands in palette [`42dff52`](https://github.com/dannyben/commando/commit/42dff52)
- Prevent stale selection highlight during adjacent folder loading [`849ccfc`](https://github.com/dannyben/commando/commit/849ccfc)
- Narrower command palette [`6b115d5`](https://github.com/dannyben/commando/commit/6b115d5)
- Use slash to filter [`436317e`](https://github.com/dannyben/commando/commit/436317e)
- Force single instance [`18dda84`](https://github.com/dannyben/commando/commit/18dda84)
- Add Windows context menu [`7c6f07d`](https://github.com/dannyben/commando/commit/7c6f07d)
- Add drag outside and arm-drag [`f582831`](https://github.com/dannyben/commando/commit/f582831)
- Ignore in-app arm-drag drops [`bb074a3`](https://github.com/dannyben/commando/commit/bb074a3)
- Pasting of image data stream creates image file [`5179e0a`](https://github.com/dannyben/commando/commit/5179e0a)
- Compare [`v0.1.0..v0.2.0`](https://github.com/dannyben/commando/compare/v0.1.0..v0.2.0)


v0.1.0 - 2026-10-12
----------------------------------------

- Initial list interaction [`155db73`](https://github.com/dannyben/commando/commit/155db73)
- Fix Alt+D bell [`c0bd5da`](https://github.com/dannyben/commando/commit/c0bd5da)
- Show drive list [`ceaefd7`](https://github.com/dannyben/commando/commit/ceaefd7)
- Update theme [`6900520`](https://github.com/dannyben/commando/commit/6900520)
- Do not require colon when changing drives [`1ba5659`](https://github.com/dannyben/commando/commit/1ba5659)
- Ctrl+Right/Left opens dir in adjacent panel [`ab055fa`](https://github.com/dannyben/commando/commit/ab055fa)
- Tab/Shift+Tab move between panels [`2552be8`](https://github.com/dannyben/commando/commit/2552be8)
- Rename to commando [`5bf4b39`](https://github.com/dannyben/commando/commit/5bf4b39)
- Allow selecting multiple files [`79c7bb2`](https://github.com/dannyben/commando/commit/79c7bb2)
- Remove trailing slash from dirs [`e296a49`](https://github.com/dannyben/commando/commit/e296a49)
- Allow choosing meta column [`447d8eb`](https://github.com/dannyben/commando/commit/447d8eb)
- Add F2 to rename [`3481ea4`](https://github.com/dannyben/commando/commit/3481ea4)
- Implement footer message channels [`e7a072a`](https://github.com/dannyben/commando/commit/e7a072a)
- Remember meta column state [`b3a6c80`](https://github.com/dannyben/commando/commit/b3a6c80)
- Ctrl+R to refresh panel [`e9f6060`](https://github.com/dannyben/commando/commit/e9f6060)
- Ctrl+N/Ctrl+Shift+N to create new file/folder [`5bafcc3`](https://github.com/dannyben/commando/commit/5bafcc3)
- Del recycles [`7665007`](https://github.com/dannyben/commando/commit/7665007)
- Implement Ctrl+C/V/X [`3052dd7`](https://github.com/dannyben/commando/commit/3052dd7)
- Implement Overwrite/Cancel interaction model [`48f89bd`](https://github.com/dannyben/commando/commit/48f89bd)
- Implement bulk copy/move [`e33e917`](https://github.com/dannyben/commando/commit/e33e917)
- Cancel panel operation on defocus [`1ab4440`](https://github.com/dannyben/commando/commit/1ab4440)
- Ctrl+D to duplicate files [`dd30d26`](https://github.com/dannyben/commando/commit/dd30d26)
- Fix sort to exclude extension [`b137c72`](https://github.com/dannyben/commando/commit/b137c72)
- Consolidate file transfers and harden move safety [`43bfa01`](https://github.com/dannyben/commando/commit/43bfa01)
- Use native Windows operations for file ops [`3e26b29`](https://github.com/dannyben/commando/commit/3e26b29)
- F5/F6 to copy/move to panel [`97ecfcd`](https://github.com/dannyben/commando/commit/97ecfcd)
- Shift+Right/Left to move panels [`9e7d3ee`](https://github.com/dannyben/commando/commit/9e7d3ee)
- Ctrl+H to cycle through 3 hidden visibility modes [`46b5652`](https://github.com/dannyben/commando/commit/46b5652)
- Centralize foreground interaction state and lifecycle [`660cb17`](https://github.com/dannyben/commando/commit/660cb17)
- Auto refresh panels on change [`b651cd3`](https://github.com/dannyben/commando/commit/b651cd3)
- Update vulnerable deps [`ffffcc5`](https://github.com/dannyben/commando/commit/ffffcc5)
- Prepare initial public release [`9d7b7f5`](https://github.com/dannyben/commando/commit/9d7b7f5)
- Fix initial cross-platform CI checks [`a49292a`](https://github.com/dannyben/commando/commit/a49292a)
- Fix Windows validation and simplify public repository [`ca4c9d6`](https://github.com/dannyben/commando/commit/ca4c9d6)
- Compare [`v0.1.0`](https://github.com/dannyben/commando/compare/v0.1.0)


