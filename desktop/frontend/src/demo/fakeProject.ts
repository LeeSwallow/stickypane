// Dev only: a project service over made-up data, for the screens page. Its
// shapes are kinds.list answers saved from a real bridge (kinds.json, and
// kinds-ko.json for {"language": "ko"});
// note.create refuses a few values the way the bridge does, so the create
// form's errors can be seen. The calls that arrange notes are kept in
// window.__demoCalls, and &fail=arrange,place makes those refuse, for the
// e2e checks (desktop/scripts/e2e-resize.mjs); &failcode=no_board gives
// the refusal the code the shell gives an error it knows.
import type { Board } from '../board/model'
import type { BoardApi } from '../services/board'
import { layoutOf, type Layout } from '../services/canvas'
import type { Shape } from '../services/create'
import type { ProjectApi } from '../services/project'
import kinds from './kinds.json'
import kindsKo from './kinds-ko.json'
import { THEMES } from './themes'

// The layout is kept in memory: a note torn off here shows on the shelf;
// note is the note a torn-off window's status names.
const asked = new URLSearchParams(globalThis.location?.search ?? '')
const failing = new Set((asked.get('fail') ?? '').split(','))
const failCode = asked.get('failcode')
const calls: { method: string; params: unknown }[] = []
;(globalThis as { __demoCalls?: typeof calls }).__demoCalls = calls
async function kept(method: string, params: unknown): Promise<void> {
  calls.push({ method, params })
  if (failing.has(method)) throw Object.assign(new Error(`${method} refused (demo)`), failCode ? { cause: { code: failCode } } : {})
}

export function fakeProject(board: Board, mode: string, lang: string, start: Partial<Layout> = {}, note = ''): ProjectApi {
  const status: BoardApi['status'] = async () => ({ window: 1, path: '/Users/min/Projects/Personal/stickypane', state: 'ready', pinned: true, version: '0.4.0', note })
  let prefs = { hotkey: 'Option+Space', language: lang, mode }
  let layout = layoutOf(start)
  return {
    status,
    load: async () => board,
    act: async () => {},
    arrange: (p) => kept('arrange', p),
    order: (tab, names) => kept('order', { tab, names }),
    open: async () => {},
    // one page of a made-up file, so the diff note's lines can be seen
    diffPage: async (q) => ({
      path: q.file,
      status: 'M',
      where: q.where,
      hunks: [
        {
          header: '@@ -1,3 +1,3 @@',
          lines: [
            { op: ' ', text: 'package main' },
            { op: ' ', text: '' },
            { op: '-', text: 'var gap = 1' },
            { op: '+', text: 'var gap = 2' },
          ],
        },
      ],
      page: q.page,
      pages: 1,
    }),
    diffPR: async () => ({ pr: null }),
    pin: (on) => kept('pin', on),
    makeBoard: async () => {},
    openSettings: async (section = 'board') => {
      const q = new URLSearchParams(location.search)
      q.set('screen', 'settings-' + section)
      location.search = q.toString()
    },
    prefs: async () => prefs,
    archive: async () => {},
    trash: async () => {},
    restore: async () => {},
    move: async (note) => ({ note }),
    run: async () => ({ code: 0, took: 120 }),
    send: async () => ({}),
    kinds: async (l) => (l === 'ko' ? kindsKo : kinds) as unknown as Shape[],
    async create(r) {
      const v = r.options.view
      if (r.kind === 'chart' && typeof v === 'string' && !['bar', 'spark', 'heat'].includes(v))
        throw new Error(`bad option: view of a chart: "${v}" is not one of bar, spark, heat`)
      const s = r.options.status
      if (r.kind === 'api' && typeof s === 'string') throw new Error(`bad option: status of a api: "${s}" is not a number`)
      return { note: `${r.tab ? r.tab + '/' : ''}${r.title || 'note'}.md` }
    },
    themes: async () => THEMES,
    settings: async () => board.settings,
    setSettings: async () => ({}),
    appPrefs: async () => prefs,
    setAppPrefs: async (p) => void (prefs = p),
    layout: async () => layout,
    setMode: async (m) => void (layout = { ...layout, mode: m }),
    setSnap: async (on) => void (layout = { ...layout, snap: on }),
    resetPlaces: async () => void (layout = { ...layout, places: {} }),
    async place(places) {
      await kept('place', places)
      layout = { ...layout, places: { ...layout.places, ...places } }
    },
    tearOff: async (n) => void (layout = { ...layout, torn: { ...layout.torn, [n]: { screenX: 0, screenY: 0, w: 360, h: 420, pinned: true } } }),
    tearOffAll: async (ns) =>
      void (layout = { ...layout, torn: { ...layout.torn, ...Object.fromEntries(ns.map((n) => [n, { screenX: 0, screenY: 0, w: 360, h: 420, pinned: true }])) } }),
    async putBackAll(ns) {
      const torn = { ...layout.torn }
      for (const n of ns) delete torn[n]
      layout = { ...layout, torn }
    },
    async putBack(n) {
      const torn = { ...layout.torn }
      delete torn[n ?? note]
      layout = { ...layout, torn }
    },
    onLayout: () => () => {},
  }
}
