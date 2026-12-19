// What board.load says of the shapes this folder draws beyond note,
// checklist and board (board/model.ts has those): each shape's Kind.Data
// as JSON (internal/core/widget/*/model.go). The app reads these and never the
// note's file; what it changes goes back as note.act, note.run or
// note.send.

/** A form's line (internal/core/widget/form Line). */
export interface FormLine {
  kind: 'text' | 'option' | 'detail' | 'field' | 'buttons'
  text: string
  /** the question an option or a field answers */
  group?: string
  /** a ( ) option: one of its question */
  radio?: boolean
  checked?: boolean
  labels?: string[]
}
export interface FormData {
  lines: FormLine[]
  /** the button pressed, "" while not submitted */
  submitted: string
  /** when, RFC 3339 */
  at: string
}

export interface ChartPoint {
  label: string
  /** the number as written */
  text: string
  /** null when it is not a finite number */
  value: number | null
}
export interface ChartData {
  view: 'bar' | 'spark' | 'heat'
  prose: string[]
  points: ChartPoint[]
}

/** A row of a diff note's list (internal/core/widget/diff Worktree). */
export interface DiffWorktree {
  name: string
  path: string
  base?: string
  files: number
  add: number
  del: number
  /** files changed and not committed yet; none when 0 */
  pending?: number
  closed?: boolean
  current?: boolean
  error?: string
}
/** One changed file (internal/adapter/git Change). */
export interface DiffFile {
  /** "A", "D", "M", "R", "C" or "T" */
  status: string
  old?: string
  path: string
  add: number
  del: number
  binary?: boolean
  /** "" committed since the base, "uncommitted" or "untracked" */
  where?: string
}
/** A diff note's Data: the list, never the lines (bridge DiffData). */
export interface DiffData {
  worktree: string
  base: string
  pinned: boolean
  worktrees: DiffWorktree[]
  overlaps: { path: string; by: string[] }[]
  files: DiffFile[]
  error?: string
}
export interface DiffLine {
  /** " " kept, "+" added, "-" removed, "\\" no newline at the end */
  op: string
  text: string
}
/** What diff.page answers: one page of one file's lines (bridge DiffPage). */
export interface DiffPage {
  path: string
  old?: string
  status: string
  where?: string
  oldMode?: string
  newMode?: string
  similarity?: string
  binary?: boolean
  hunks: { header: string; lines: DiffLine[] }[]
  page: number
  pages: number
  cut?: boolean
}
/** The pull request of a worktree's branch, as gh says it. */
export interface DiffPR {
  title: string
  state: string
  url: string
}

export interface LogData {
  lines: string[]
}

export interface ChatMessage {
  day: string
  who: string
  clock: string
  text: string
}
export interface ChatData {
  messages: ChatMessage[]
}

export interface ScriptData {
  source: string
  lang: 'sh' | 'ps1'
}

/** One request of a .http note, as the terminal lists it. */
export interface Requested {
  /** what note.send takes */
  title: string
  method: string
  where: string
  asserts: number
  hooks: boolean
  /** the request as written under its request line */
  block: string[]
}
export interface ApiData {
  source: string
  env?: string
  requests?: Requested[]
}

export interface HtmlData {
  html: string
}

/** dataOf is a note's data as T, or the empty value when it has none. */
export const dataOf = <T>(data: unknown, empty: T): T => (data && typeof data === 'object' ? (data as T) : empty)
