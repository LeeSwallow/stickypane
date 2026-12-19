# 02. 시스템 아키텍처

> 상태: Draft · 2026-10-28 · 양식: [C4 Model](https://c4model.com/) (Context → Container → Component) + [arc42](https://arc42.org/) (Building Block View, Runtime View, Deployment View, Crosscutting Concepts)

## 2.1 아키텍처 스타일 요약

| 관점 | 선택 | 근거 |
|---|---|---|
| 앱의 정체 | **같은 폴더의 두 번째 화면**. 자기 데이터 모델이 없다 | VISION 1, [ADR-0001](adr/0001-second-screen-of-the-same-folder.md) |
| 본체와의 연결 | 앱이 **`stickypane bridge`를 자식 프로세스로 띄우고 stdio JSON으로 대화**한다 | `internal/`은 다른 모듈에서 import할 수 없다. 네트워크 listener를 열지 않는다 ([ADR-0002](adr/0002-bridge-over-stdio.md)) |
| shape의 계약 | `widget.Kind`에 **`Data`(무엇을 말하는가)와 `Act`(클릭을 어떤 Op로 바꾸는가)** 두 필드를 더한다 | 쓰기는 지금처럼 `doc.Op` → `store.Apply` 하나 ([ADR-0005](adr/0005-kind-data-and-act.md)) |
| 앱 셸 | **Wails**(Go + 시스템 webview), 별도 모듈 `desktop/` | 언어 하나(Go), 서버 없음, MIT ([ADR-0003](adr/0003-wails-app-shell.md)) |
| 프런트엔드 | **Svelte 5 + Vite + TypeScript**, 렌더러는 unified · Shiki · Mermaid · KaTeX · rough.js | [ADR-0012](adr/0012-frontend-stack.md) |
| HTML 노트 | **샌드박스 iframe**, 보기 전용 | [ADR-0006](adr/0006-html-notes-view-only.md) |
| 설정 | 보기 방식 `view`, 스타일 `style`을 `sticky.json` 루트에. 색은 기존 `theme` | [ADR-0004](adr/0004-view-mode-in-sticky-json.md), [ADR-0008](adr/0008-two-theme-axes.md) |
| 홈과 세션 | 본체가 `~/.stickypane/events/*.jsonl`·`run/*.json`에 기록, 앱이 SQLite로 색인 | [08](08-app-home-and-sessions.md), [ADR-0013](adr/0013-home-registry-events-and-sqlite.md) |
| 플랫폼 | 앱은 macOS·Linux | [ADR-0014](adr/0014-macos-and-linux-only.md) |

## 2.2 C4 Level 1 — 시스템 컨텍스트

```mermaid
flowchart TB
  user(["👤 사용자<br/>보고, 체크하고, 답한다"])
  agent(["🤖 에이전트들<br/>Claude Code · Codex · ..."])
  folder[(".sticky/<br/>노트 파일 + sticky.json")]
  tui["stickypane<br/>터미널 board"]
  ov["stickypane 앱<br/>데스크톱 창"]

  agent -->|"파일 쓰기 · stickypane 명령 · MCP"| folder
  tui <-->|"읽기 · doc.Op"| folder
  ov <-->|"bridge 경유 읽기 · doc.Op"| folder
  user --> tui
  user --> ov
```

에이전트와 앱 사이에는 화살표가 없다. 둘은 **폴더를 통해서만** 만난다(VISION 2·3).

## 2.3 C4 Level 2 — 컨테이너

```mermaid
flowchart LR
  subgraph main["모듈 github.com/LeeSwallow/stickypane (기존)"]
    cli["stickypane<br/>CLI · TUI · MCP"]
    bridge["stickypane bridge<br/>stdio JSON 서버<br/>(새 front end)"]
  end
  subgraph app["모듈 .../stickypane/desktop (새)"]
    shell["Wails 셸 (Go)<br/>창 · 단축키 · 핀 · 트레이"]
    web["webview 프런트엔드<br/>Svelte · 렌더러 · Motion"]
    sandbox["샌드박스 iframe<br/>HTML 노트"]
  end
  folder[(".sticky/")]

  shell -- "exec, stdin/stdout" --> bridge
  shell <-- "Wails 바인딩" --> web
  web -- "srcdoc, postMessage 없음" --> sandbox
  bridge <--> folder
  cli <--> folder
```

| 컨테이너 | 책임 | 하지 않는 것 |
|---|---|---|
| `stickypane bridge` | board를 읽어 JSON으로 내보내고, 바뀌면 알리고, 행동을 `doc.Op`로 적용한다 | 창·렌더링 |
| Wails 셸 | 창 생성, 전역 단축키, 핀(always-on-top), 프로젝트별 창 관리, bridge 프로세스 수명 | 노트를 읽거나 쓰기 (전부 bridge로) |
| 프런트엔드 | 그리기, Motion, 클릭을 행동으로 바꿔 셸에 전달 | 파일 접근, 네트워크 |
| 샌드박스 iframe | `.html` 노트 표시 | 부모 창·바인딩·네트워크 접근 |

## 2.4 C4 Level 3 — 본체 쪽 컴포넌트

```mermaid
flowchart TB
  bridge["internal/surface/bridge (layer 50)<br/>요청 처리 · watch 구독"]
  api["internal/usecase/api (40)<br/>Index · Write · Apply(신규)"]
  kinds["internal/core/kinds (30)<br/>Registry"]
  w["internal/core/widget/&lt;shape&gt; (22)<br/>Data · Act (신규)"]
  store["internal/adapter/store (10)<br/>Load · Apply · Watch · SetRoot"]
  theme["internal/core/theme (0)<br/>팔레트"]
  bridge --> api --> kinds --> w --> store
  bridge --> store
  bridge --> theme
```

### 2.4.1 `Kind`에 더하는 두 필드

```go
// Data, when set, is what a note of this kind says, as a value that
// encodes to JSON: the items of a checklist, the columns of a board.
// A screen other than the terminal draws from it.
Data func(d doc.Document) any

// Act, when set, turns an action a screen asks for, such as ticking the
// third item, into the change to make. It is what a key does in Update,
// for a screen without keys.
Act func(d doc.Document, a Action) (doc.Op, error)
```

```go
// Action is a request from a screen: Name is the shape's own verb
// ("toggle", "move", "choose"), Args what it applies to.
type Action struct {
	Name string            `json:"name"`
	Args map[string]string `json:"args,omitempty"`
}
```

- `Data`는 각 shape가 이미 갖고 있는 `read()` 결과를 export 가능한 구조로 옮기는 수준이다. 예: checklist는 `{items:[{text, checked, done}], done, total}`.
- `Act`는 `ops.go`에 이미 있는 Op(`checklist.Toggle`, `board.MoveCard`, `form.Choose`/`Fill`/`Submit` 등)를 고른다. 새 쓰기 로직은 없다.
- 행동은 **위치(index)로** 가리킨다. 이름으로 가리키는 CLI(`widget.Pick`)와 달리 화면은 무엇을 눌렀는지 정확히 안다. 다만 파일이 그사이에 바뀌었을 수 있으므로, 행동에 노트의 **버전**(파일 크기·수정 시각 또는 내용 해시)을 함께 보내고, 다르면 거절한 뒤 화면이 다시 그린다.

### 2.4.2 shape별 Data와 Act

| shape | Data (요지) | Act |
|---|---|---|
| note | `{markdown}` | — |
| checklist | `{items:[{text,checked,done}], done, total}` | `toggle(i)`, `add(text)` |
| board | `{columns:[{title, cards:[{text, details, who, moved, stalled}]}]}` | `move(col,i,to,at)`, `add(col,text)` |
| chart | `{kind, series:[{label, value}]}` 등 | — |
| form | `{fields:[...], submitted, answers}` | `choose(field,option)`, `fill(field,text)`, `submit(label)` |
| logview | `{lines:[...], tail:true}` | — |
| script | `{source, lang, lastRun}` | `run` (사용자 확인 후) |
| chat | `{messages:[{who, at, text}]}` | `say(text)` |
| api | `{requests:[...], last}` | `send(i)` (사용자 확인 후) |
| **html (신규)** | `{html}` | — |

정확한 필드는 구현자가 정한다. 원칙은 **파일에서 읽을 수 있는 것만** 담는다는 것이다(VISION 1).

**규약.**

- **시각.** Data의 기계용 시각은 `when.Moment`가 쓰는 RFC 3339다. 예외는 둘: form의 `at`은 파일의 `submitted_at` 글자 그대로이고, chat의 `day`·`clock`은 터미널이 보여 주는 표시 문자열이다.
- **Act 인자 이름**(`args`, 모두 문자열). checklist: `i`(`toggle`), `text`(`add`). board: `col`, `i`, `to`, `at`(`move`), `col`, `text`(`add`). form: `line`(`choose`·`fill`), `text`(`fill`), `label`(`submit`). chat: `text`, `who`(`say`; `who`가 비면 bridge가 사용자 이름 규칙으로 채운다).

### 2.4.3 `stickypane bridge` 프로토콜

한 줄에 JSON 하나(newline-delimited JSON). 요청에는 `id`가 있고, 알림에는 없다.

| 방향 | 메시지 | 내용 |
|---|---|---|
| → | `hello` | `{protocol, version, project}`. 프로토콜 버전이 다르면 앱이 업데이트 안내를 띄운다 |
| → | `board.load` | `{title, tabs, settings, palette}`. 노트는 터미널이 그리는 순서(고정 먼저, `tab.order`, 이름순). 노트마다 `name`·`tab`·`title`·`kind`·`icon`·`open`·`size`·`sized`(크기를 고른 노트인지: 고른 노트는 폭을 지킨다)·`rows`·`color`·`pinned`·`version`·`summary`·`data`·`modTime`, 심볼릭 링크면 `linked`와 `target`, 읽을 수 없으면 `error`. 책은 `pages`(같은 형식)와, 한 쪽씩 보이면 `paging: "single"`. `worktrees/`의 책은 그 워크트리의 `state`(`closed`·`waiting`·`running`·`open`, 이 순서로 앞선 것)와 `waiting`(답 없는 form 수). 보드가 계산한다(`worktree.List`, 쓰지 않고 읽기만). `settings`는 `{theme, style, view, language:{choice, resolved}, tab, time, editor, stale}`, `palette`는 고른 테마의 색 |
| → | `board.index` | `{entries}`: `api.Index`와 같다. 노트마다 `tab`·`name`·`kind`·`icon`·`title`·`summary`·`gist`·`open`·`modified`·`links`·`backlinks` |
| → | `kinds.list` `{language?}` | 카탈로그. 예시는 `language`(창이 그리는 언어, `ko`·`en`)로, 없으면 보드의 언어로 쓴다(`i18n` 번역의 `examples`, 없는 모양은 영어). 모양마다 `{name, icon, label, blurb, example, data, options}`. `example`은 예시 파일 전체, `data`는 그 예시의 `Kind.Data`, `options`는 만들기 폼의 필드 `[{name, type, label, choices?, default}]`(`type`은 `text`·`lines`·`choice`·`number`·`bool`, `label`은 영어 문구이자 번역 키; 없으면 `[]`) |
| → | `note.act` `{note, version, action}` | `Kind.Act` → `store.Apply`. 결과 `{version}`. 버전이 다르면 `stale`. chat의 `say`는 `who`가 비면 터미널과 같은 규칙(`$STICKYPANE_USER` → git `user.name` → 로그인)으로 채운다 |
| → | `themes.list` | `{themes}`: 모든 테마의 색, `board.load`의 `palette`와 같은 모양. 순서는 터미널과 같다(어두운 것 먼저, 이름순). 앱의 테마 고르기 목록과, 모드가 짝의 다른 쪽을 원할 때 그 색을 여기서 얻는다(앱은 팔레트 사본을 두지 않는다) |
| → | `note.create` `{tab, kind, title, body}` 또는 `{tab, kind, title, options}` | "+ 새 노트". `tab`은 탭, 책(`탭/책`) 또는 맨 위(`""`)이고, 책이면 새 페이지가 된다(`api.CreateFrom`, 없으면 `not_found`). `api.Create`: 파일을 배타적으로 만들어, 같은 이름이 생기면 덮어쓰지 않고 `-2`, `-3`을 붙인다. 파일이 따로인 모양(script·html·api)은 카탈로그 `a`처럼 그 확장자(`.sh`, `.html`, `.http`)로, 본문이 없으면 그 모양의 템플릿으로 만든다(front matter 없음). `options`를 주면 앱은 본문을 쓰지 않는다: 모양의 `Kind.Compose`가 `kinds.list`의 옵션으로 파일을 쓴다(값은 문자열·숫자·true/false, `lines`는 문자열 목록도 된다). `body`와 함께 주거나, 모르는 옵션·틀린 값이면 `bad_request`로 옵션 이름을 말한다. 결과 `{note}` |
| → | `note.arrange` `{note, open?, size?, rows?, pin?, color?, title?, paging?, worktree?, base?}` | `stickypane set`과 같은 길(`api.Set`, `arrange.Change`). 빈 `size`·`color`·`title`·`paging`과 `rows: 0`은 선택을 되돌린다. `paging`은 책(또는 그 페이지)에만 쓴다. `worktree`와 `base`는 diff 노트에만 쓰고, 터미널의 `enter`와 `b`처럼 `sticky.json`의 그 노트 항목에 둔다. git에 없는 워크트리는 `not_found`, 커밋이 아닌 기준은 `bad_request`. 책의 페이지는 책의 배치를 따르고 제목만 자기 것이다. `note.view`를 대체했다(제거됨) |
| → | `tab.order` `{tab, order[]}` | 탭의 노트 순서(전체 이름). 터미널 `{` `}`가 쓰는 `store.SetOrder`. 그 탭의 노트만, 중복 없이 |
| → | `note.move` `{note, to}` | `api.MoveTo`(= `api.Move`). `to`는 `"."`(최상위), `"폴더/"`(책), 새 이름. 결과 `{note}`는 옮겨진 이름 |
| → | `note.archive` / `note.trash` / `note.restore` `{note}` | `api.Archive` / `api.Remove` / `api.Restore`(책은 `store`로 직접). restore는 휴지통에 없으면 `not_found` |
| → | `note.run` `{note}` | 스크립트를 실행하고 끝나면 `{code, took}`(밀리초). 확인은 앱이 이미 받았다. 세션이 끝나면 실행 중인 스크립트는 중단된다 |
| → | `note.send` `{note, request}` | `.http` 노트의 요청 하나를 보낸다(`httpfile.SendNote`, 터미널과 같다). `request`는 제목 또는 1부터 센 번호. 끝나면 `{status, text, took, failed, end, log}` |
| → | `note.open` `{note}` | 편집기로 연다(O2). bridge는 GUI 앱의 자식이라 터미널이 없다: `$VISUAL`이 GUI 편집기(`code`, `zed`, `subl` 등 `env`가 아는 목록)면 그것으로, 아니면 macOS `open -t`, Linux `xdg-open`. 기다리지 않는다. 바뀐 내용은 watch로 돌아온다. 책(폴더)은 열지 않고 `bad_request`: 그 페이지를 연다 |
| → | `diff.page` `{note, file, where?, page?}` | diff 노트가 나열한 파일 하나의 줄을 한 쪽(400줄)씩: `{path, old?, status, where?, oldMode?, newMode?, similarity?, binary?, hunks:[{header, lines:[{op, text}]}], page, pages, cut?}`. git은 이때 읽는다(한 파일에 1 MiB까지, 넘으면 `cut`). `board.load`의 diff 노트 `data`는 목록뿐이다: `{worktree, base, pinned, worktrees, overlaps, files, error?}`. 없는 파일과 사라진 워크트리는 `not_found`, 범위 밖 쪽은 `bad_request` |
| → | `diff.pr` `{note}` | 그 노트가 보이는 워크트리의 풀 리퀘스트 `{pr: {title, state, url} \| null}`. `gh`가 답할 때만 있고, 네트워크를 쓸 수 있어 세션은 기다리지 않는다 |
| → | `settings.get` / `settings.set` `{theme \| style \| view \| language \| columns}` | `settings.get`은 `board.load`의 `settings`. `settings.set`은 값을 모두 검사한 뒤에야 쓴다 |
| ← | `board.changed` `{notes, removed, events, settings?, palette?}` | `store.Watch` 신호마다. 바뀐 노트(`board.load` 모양)·사라진 이름·`Kind.Events`의 사건. 루트 `sticky.json`의 설정이 바뀌었으면(에이전트의 `show`가 바꾼 `tab`, 터미널에서 고른 테마·언어 등) `settings` 전체를, 테마가 바뀌었으면 `palette`도 |
| ← | 오류 응답 | `{id, error:{code, message}}`. `code`는 `bad_request` · `not_found` · `stale` · `failed` |

모든 변경 뒤 bridge는 `api.Derive`를 불러 파생 차트를 터미널처럼 갱신한다. 세션은 입력이 닫히거나 컨텍스트가 끝나면 끝나고, 그때 실행 중인 스크립트를 중단한다(스크립트가 bridge를 붙들고 있지 않는다).

사건(`Kind.Events`)을 함께 보내는 이유: "카드가 Doing에서 Review로 갔다"를 화면이 직접 비교해 추측하지 않고, `stickypane watch --json`과 같은 사건을 그대로 받아 Motion을 고른다([04](04-motion.md)).

## 2.5 핵심 시퀀스

### 2.5.1 에이전트가 카드를 옮긴다

```mermaid
sequenceDiagram
  participant A as 에이전트
  participant F as .sticky/work.md
  participant B as stickypane bridge
  participant S as Wails 셸
  participant W as 프런트엔드
  A->>F: stickypane card work move payments --to Review
  F-->>B: fsnotify (100ms debounce)
  B->>B: store.Load (바뀐 파일만), Kind.Data, Kind.Events
  B-->>S: board.changed {work.md, data, events:[card.moved payments Doing→Review]}
  S-->>W: 이벤트
  W->>W: FLIP 이동 → 탁 붙음 → 하이라이트
```

### 2.5.2 사용자가 앱에서 체크한다

```mermaid
sequenceDiagram
  participant W as 프런트엔드
  participant S as Wails 셸
  participant B as bridge
  participant F as .sticky/plan.md
  participant A as 에이전트
  W->>W: 즉시 체크 그리기 (optimistic)
  W->>S: act(plan.md, v42, toggle 3)
  S->>B: note.act
  B->>B: 버전 확인 → checklist.Toggle → Kind.Tend(완료 시각) → store.Apply
  B->>F: 쓰기
  B-->>W: ok v43
  F-->>A: 다음에 읽을 때 [x] · stickypane watch는 item.ticked
  Note over W,B: 버전이 다르면 error → 화면이 최신 Data로 되돌린다
```

### 2.5.3 보기 방식에 따라 띄우기

```mermaid
flowchart TD
  start["stickypane (인자 없음)"] --> v{"sticky.json view"}
  v -- "terminal (기본)" --> tui["TUI"]
  v -- "overlay" --> has{"앱 설치됨?"}
  has -- 예 --> launch["앱에 이 프로젝트 창을 연다<br/>TUI는 띄우지 않음"]
  has -- 아니오 --> tui2["TUI + 한 줄 안내<br/>brew install --cask LeeSwallow/tap/stickypane"]
  v -- "both" --> both["앱 창을 열고 TUI도 띄운다"]
```

앱이 이미 떠 있으면 같은 프로세스에 창만 하나 더 연다(단일 인스턴스). 앱을 찾고 호출하는 방법(Linux는 PATH의 `stickypane-app`, macOS는 `open -a stickypane`)은 `internal/adapter/env`가 안다.

## 2.6 레이어와 모듈

| 변경 | 위치 | 레이어 |
|---|---|---|
| `Kind.Data`, `Kind.Act`, `widget.Action` | `internal/core/widget` | 20 (기존) |
| 각 shape의 `Data`·`Act` | `internal/core/widget/<shape>/` | 22 (기존). 파일 규칙상 `model.go`(Data)와 `ops.go`(Act)에 둔다 |
| `html` shape | `internal/core/widget/html/` (신규) | 22. `kind.go` … `events.go` 6파일 규칙을 따르고 `internal/core/kinds`에 한 줄 |
| `api.Apply(name, version, action)` | `internal/usecase/api` | 40 |
| `internal/surface/bridge` | 신규 | 50, `internal/surface/app`·`internal/surface/mcp`와 나란히 |
| `internal/adapter/registry` | 신규 | 5. `internal/core/when`만 쓰는 잎 패키지에 가깝다. 명령 표(60)와 front end(50)가 부른다 |
| `bridge` 명령 | `cmd/stickypane` 명령 표에 한 줄 | 60 |
| 앱 | `desktop/` 별도 `go.mod` | 본체 레이어 표 밖. 본체를 import하지 않는다. 앱 안의 층은 §2.6.1 |

### 2.6.1 앱 모듈의 레이어

앱 모듈(`desktop/`)은 안쪽에서 바깥쪽으로 다섯 층이다([ADR-0018](adr/0018-app-layers.md)). 한 패키지는 자기보다 낮은 층만 import하고, 도메인과 유스케이스는 파일·DB·프로세스·Wails를 import하지 않는다. `desktop/internal/layers`의 테스트가 이 둘을 확인한다.

| 층 | 패키지 | 하는 일 |
|---|---|---|
| 도메인 (0) | `internal/index/model`, `internal/install/model`, `internal/prefs`, `internal/canvas`, `internal/hotkey`, `internal/remote` | 값과 규칙. 레지스트리 기록 해석, 하루 집계, 지워진 프로젝트 처리, 홈 목록 묶기. 캔버스의 노트 자리와 떼어낸 노트 창의 틀(사라진 노트 잊기, 이름 바꾸기, 겹침 순서). 터미널 명령의 링크 자리, 앱의 사본인지, 앞선 옛 사본을 고치는 법, setup이 돌 수 있는 폴더. 전역 단축키로 쓸 수 있는 조합(수정키, 시스템이 쓰는 조합). 원격 보드의 키(`ssh://<호스트><경로>`)와 ssh 명령줄(따옴표 처리 포함). I/O 없음 |
| 포트 (10) | `internal/index/ports`, `internal/install/ports` | 유스케이스가 바깥에 바라는 것: `ProjectRepository`·`DayRepository`·`SessionRepository`·`IngestLog`·`Store`(작업 단위), `Records`, `Boards`, `Clock`, `ProcessChecker`. 설치는 `Runner`(프로그램 실행)·`Files`·`Admin`(관리자 권한) |
| 유스케이스 (20) | `internal/index/service`, `internal/install/service` | `Ingest`·`Prune`·`Sessions`·`Restore`·`Retitle`. 트랜잭션 경계를 여기서 정하고 포트로만 일한다. 설치는 `Command`·`Install`·`Uninstall`·`Connect`·`Init`([09 §9.4](09-distribution.md#94-첫-실행-연결)) |
| 어댑터 (30) | `internal/index/gormstore`(GORM + `glebarez/sqlite`), `registryfs`(`~/.stickypane` 읽기 전용), `boardfs`, `procs`(`ps`), `internal/bridgeclient`, `internal/install/osys`(os/exec, 파일, osascript·pkexec), `internal/sshconfig`(`~/.ssh/config`의 Host 별칭 목록, 읽기만) | 포트의 구현 |
| 조립 (40) · 화면 (50–60) | `internal/index`, `internal/shell`, `main.go` | 부품을 잇고 창에 낸다 |

색인은 `~/.stickypane`을 읽기만 한다. 지우는 것은 본체(`registry.Prune`)뿐이고, 프로젝트 제목은 `sticky.json`을 직접 읽지 않고 bridge의 `board.load`가 답한 `title`로 셸이 `Retitle`한다.

주의할 점 두 가지(구현자 확인 필요):

- 스크립트 실행은 `internal/adapter/runner`(12)로 내려가 있다(Task 9). 요청 보내기는 처음부터 `internal/adapter/httpfile`(5)에 있어 옮길 필요가 없었다.
- `Kind.Tend`(완료 시각 기록)는 지금 `api`가 부른다. `api.Apply`도 같은 경로를 타야 한다. 시각은 `internal/core/when`으로만 쓴다(AGENTS.md).

## 2.7 HTML 노트 격리

```mermaid
flowchart LR
  file[".sticky/report.html"] -->|"bridge: Data {html}"| web["프런트엔드"]
  web -->|"iframe srcdoc"| ifr["iframe sandbox=allow-scripts<br/>(allow-same-origin 없음)"]
  ifr -. "차단" .-> net["외부 네트워크<br/>CSP default-src 'none'; img-src data:; style-src 'unsafe-inline'; script-src 'unsafe-inline'"]
  ifr -. "차단" .-> bind["Wails 바인딩 · 부모 DOM"]
```

- `allow-same-origin`이 없으므로 iframe은 불투명 origin이다. 부모의 바인딩·저장소·DOM에 닿지 않는다.
- CSP를 `<meta>`로 주입해 외부 요청을 막는다. 이미지는 `data:`만.
- 높이는 iframe 안의 작은 스크립트가 `postMessage`로 알려 줄 수 있지만, **부모는 숫자 하나만 받는다.** 그 외 메시지는 무시한다.
- srcdoc 프레임은 창의 CSP(`index.html`)도 물려받는다. 창은 인라인 스크립트를 허용하지 않고 높이 알림 스크립트 하나만 해시로 허용하므로, **페이지 자신의 스크립트는 앱에서 돌지 않는다**(HTML과 CSS만 그린다). 창의 `frame-src 'none'`은 프레임의 모든 이동(새 srcdoc 포함)을 막으므로 페이지가 바뀌면 프레임을 새로 만든다. 확인: `src/shapes/html.test.ts`, 개발 페이지 `?demo=shapes&probe=<url>`(그 주소의 서버에 요청이 하나도 오지 않아야 한다).
- 터미널 쪽 `html` shape의 `view.go`는 태그를 걷어낸 텍스트와 "앱에서 열면 그려진 모습을 볼 수 있습니다" 줄을 그린다(VISION 6: 숨기지 않는다).

## 2.8 배포

| 산출물 | 내용 | 배포 |
|---|---|---|
| `stickypane` | 기존 바이너리 + `bridge` 명령 | 기존 (Homebrew formula, GitHub release) |
| `Stickypane.app` / `stickypane-app` | Wails v3 앱, 글꼴·렌더러·`stickypane` 번들 | macOS: 손그림 DMG, Homebrew cask(이름은 [09](09-distribution.md)의 [미결정]). Linux: tar.gz. Windows는 만들지 않는다([09](09-distribution.md), [ADR-0014](adr/0014-macos-and-linux-only.md)) |

앱은 실행 시 자기 안에 든 `stickypane`을 먼저 쓰고, 없을 때만 `STICKYPANE_BIN`·PATH 등에서 찾는다([09 §9.1](09-distribution.md#91-산출물)). 버전이 맞지 않으면(bridge 프로토콜 버전) 창에 업데이트 안내를 띄운다.

## 2.9 교차 관심사

| 관심사 | 결정 |
|---|---|
| 네트워크 | 앱은 listener를 열지 않는다. 다른 컴퓨터의 보드는 사용자의 ssh로 연다(§2.10). 프런트엔드 CSP는 번들 자원만 허용 |
| 상태 | 창 위치·크기·핀은 앱 자체 설정(OS 표준 위치). 노트와 화면 배치는 `sticky.json`뿐 |
| 언어 | 화면 문구는 `internal/core/i18n`의 언어 선택(`language` 키)을 따른다. 번역 문자열은 bridge가 함께 내려 준다 |
| 접근성 | `prefers-reduced-motion`, 키보드 탐색, 대비([03 §3.10](03-design-system.md#310-접근성)) |
| 라이선스 | 본체 `scripts/licenses.sh`는 그대로. 앱 모듈과 npm 의존성은 별도 검사, 글꼴은 `THIRD_PARTY_NOTICES.md`에 |

## 2.10 원격 보드

다른 컴퓨터의 보드는 사용자의 ssh로 연다. 앱은 아무것도 listen하지 않고, 비밀번호나 키를 저장하지 않는다. 인증은 `~/.ssh/config`와 ssh-agent의 몫이다.

- **호스트 목록**: `overlay.json`의 `hosts`에 `{name, target, command, boards}`만 둔다. `target`은 ssh에 넘기는 별칭이나 `user@host`, `command`는 원격 stickypane(비우면 `stickypane`), `boards`는 원격 절대 경로.
- **키**: 원격 보드는 `ssh://<name><path>`. 창 위치, 캔버스, 홈 카드의 모습은 이 키로 이 컴퓨터에 남는다. 이 컴퓨터의 색인에는 넣지 않는다.
- **연결**: `ssh -T -o BatchMode=yes -o ConnectTimeout=10 [공유 연결] <target> -- "cd '<path>' && <command> bridge"`. 같은 bridge 프로토콜이 ssh의 표준 입출력으로 흐른다. 한 호스트의 보드들은 `ControlMaster=auto`, `ControlPersist=60`으로 연결 하나를 나눠 쓴다. 소켓 폴더는 0700이고, 경로는 소켓 길이 제한(macOS 104자) 안에 든다. 보드마다 연결은 따로 고루틴에서 열려, 느린 원격 보드가 다른 보드를 붙잡지 않는다. 연결이 안 되면 창에 ssh의 말(stderr 끝)을 그대로 보여 준다.
- **연결 확인**: `<command> version`과 `help --all`을 한 번에 물어, 버전과 `stickypane bridge`가 있는지 본다(15초). bridge가 없으면 원격 stickypane을 업데이트하라고 말한다. 바이너리를 올려 보내지 않는다.
- **ssh 설정에서 가져오기**: `internal/sshconfig`가 `~/.ssh/config`와 `Include`한 파일의 Host 별칭을 나열하고(패턴과 `Match`는 뺀다), 실제 행선지(user@hostname:port)는 `ssh -G <별칭>`에게 묻는다(3초). 설정 파일을 직접 해석하거나 고치지 않는다.
- **할 수 없는 것**: 편집기로 열기(`note.open`)와 `stickypane init`은 이 컴퓨터의 것이라 원격 보드에는 막는다. 보드는 그 컴퓨터에서 `stickypane init`으로 만든다.
- **확인용**: `STICKYPANE_SSH`가 ssh 대신 쓸 프로그램을 정한다(검증용 가짜 ssh).
