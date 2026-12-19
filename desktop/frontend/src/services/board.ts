// The board service: what a project window asks of its project's bridge,
// through the shell's ProjectService (desktop/internal/shell/services.go).
// Components call this and the other services, never the runtime (RA13);
// a test or the dev pages pass a fake of the same shape.

import { Call, Events } from '@wailsio/runtime'
import { home, project } from '../lib/shell'
import type { Action, ArrangePatch, Board } from '../board/model'
import type { DiffPage, DiffPR } from '../shapes/data'

export interface Status {
  window: number
  path: string
  state: string
  error?: string
  pinned: boolean
  version?: string
  /** the note a torn-off note's window shows; none in a board's */
  note?: string
  /** the host's name of a board on another computer; none for this computer's */
  remote?: string
}

export interface BoardApi {
  status(): Promise<Status>
  load(): Promise<Board>
  act(note: string, version: string, action: Action): Promise<unknown>
  arrange(p: { note: string } & ArrangePatch): Promise<unknown>
  order(tab: string, order: string[]): Promise<unknown>
  open(note: string): Promise<unknown>
  /** diff.page: page (from 0) of the lines of one file a diff note lists */
  diffPage(p: { note: string; file: string; where: string; page: number }): Promise<DiffPage>
  /** diff.pr: the pull request of the worktree a diff note shows, or none */
  diffPR(note: string): Promise<{ pr: DiffPR | null }>
  pin(on: boolean): Promise<unknown>
  /** makeBoard runs the app's stickypane init in a folder that had no board, its welcome note in lang (the window's language), and opens it */
  makeBoard(lang: string): Promise<void>
  prefs(): Promise<{ hotkey?: string; mode?: string; language?: string; motion?: string }>
}

export const boardService: BoardApi = {
  status: () => Call.ByName(project('Status')) as Promise<Status>,
  load: () => Call.ByName(project('Load')) as Promise<Board>,
  act: (note, version, action) => Call.ByName(project('Act'), { note, version, action }),
  arrange: (p) => Call.ByName(project('Arrange'), p),
  order: (tab, order) => Call.ByName(project('Order'), { tab, order }),
  open: (note) => Call.ByName(project('Open'), note),
  diffPage: (p) => Call.ByName(project('DiffPage'), p) as Promise<DiffPage>,
  diffPR: (note) => Call.ByName(project('DiffPR'), note) as Promise<{ pr: DiffPR | null }>,
  pin: (on) => Call.ByName(project('Pin'), on),
  makeBoard: (lang) => Call.ByName(project('MakeBoard'), lang) as Promise<void>,
  prefs: () => Call.ByName(home('Prefs')) as Promise<{ hotkey?: string; mode?: string; language?: string; motion?: string }>,
}

/** The shell's events, by name; on returns the way to stop listening. */
export interface Bus {
  on(name: string, fn: (e: { data?: unknown }) => void): () => void
}

export const events: Bus = { on: (name, fn) => Events.On(name, fn) }
