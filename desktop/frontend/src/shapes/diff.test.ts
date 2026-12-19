// @vitest-environment jsdom
// A diff note: the list a real bridge sent for a repository of four
// worktrees (board.load of internal/surface/bridge/diff.go), and the
// lines of one file as diff.page answers them. The app draws what it is
// given: it asks for a file's lines when the file is opened, and sends
// the worktree and the base chosen back as note.arrange.
import { cleanup, fireEvent, render, waitFor, within } from '@testing-library/svelte'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import type { Note } from '../board/model'
import { setLanguage } from '../i18n'
import type { DiffData, DiffPage } from './data'
import Diff from './Diff.svelte'
import { context } from './fixtures/fixtures'

beforeEach(() => setLanguage('en'))
afterEach(cleanup)

const data: DiffData = {
  worktree: 'chart',
  base: 'main',
  pinned: false,
  worktrees: [
    { name: 'main', path: '/repo', base: 'main', files: 0, add: 0, del: 0, current: true },
    { name: 'chart', path: '/wt/chart', base: 'main', files: 2, add: 6, del: 1 },
    { name: 'fix-login', path: '/wt/fix-login', base: 'main', files: 1, add: 1, del: 0, pending: 3 },
    { name: 'old', path: '/wt/old', base: 'main', files: 0, add: 0, del: 0, closed: true },
  ],
  overlaps: [{ path: 'main.go', by: ['chart', 'fix-login'] }],
  files: [
    { status: 'A', path: 'chart.go', add: 1, del: 0 },
    { status: 'M', path: 'main.go', add: 5, del: 1 },
    { status: 'M', path: 'chart.go', add: 1, del: 0, where: 'uncommitted' },
    { status: 'A', path: 'notes.txt', add: 0, del: 0, where: 'untracked' },
  ],
}

const lines: DiffPage = {
  path: 'main.go',
  status: 'M',
  hunks: [
    {
      header: '@@ -1,3 +1,7 @@',
      lines: [
        { op: ' ', text: 'package main' },
        { op: '-', text: 'func main() {}' },
        { op: '+', text: 'func main() {' },
        { op: '\\', text: 'No newline at end of file' },
      ],
    },
  ],
  page: 0,
  pages: 2,
}

let n = 0
const note = (d: Partial<DiffData> = {}): Note =>
  ({ name: `changes-${++n}.md`, tab: '', title: 'changes', kind: 'diff', icon: '±', open: true, size: '1/2', sized: false, rows: 0, color: 'green', pinned: false, version: 'v', summary: '', modTime: '2026-11-25T10:00:00Z', linked: false, data: { ...data, ...d } }) as unknown as Note

const draw = (d: Partial<DiffData> = {}, over = {}) => {
  const page = vi.fn(async (_note: string, _file: string, _where: string, at: number) => ({ ...lines, page: at }))
  const arrange = vi.fn(async () => {})
  const refresh = vi.fn()
  const view = render(Diff, { props: { note: note(d) }, context: context({ arrange, diff: { page, pr: async () => null, refresh }, ...over }) })
  return { ...view, page, arrange, refresh }
}

it('lists the worktrees, the file two of them changed and the chosen one’s files', () => {
  const { container } = draw()
  const rows = [...container.querySelectorAll('.worktrees .row')] as HTMLButtonElement[]
  expect(rows.map((r) => r.querySelector('.name')?.textContent)).toEqual(['main', 'chart', 'fix-login', 'old'])
  expect(rows[1].getAttribute('aria-pressed')).toBe('true')
  expect(rows[1].textContent).toContain('2 files')
  expect(rows[2].textContent).toContain('1 file')
  expect(rows[2].textContent).toContain('3 not committed') // what an agent at work has not committed
  expect(rows[1].textContent).not.toContain('not committed')
  expect(rows[0].textContent).toContain('here')
  expect(rows[3].disabled).toBe(true)
  expect(rows[3].textContent).toContain('closed')
  expect(container.querySelector('.overlap')?.textContent).toContain('changed in chart · fix-login')
  const files = [...container.querySelectorAll('.file')]
  expect(files.map((f) => f.querySelector('.path')?.textContent)).toEqual(['chart.go', 'main.go', 'chart.go', 'notes.txt'])
  expect(files[2].textContent).toContain('uncommitted')
  expect(files[3].textContent).toContain('untracked')
  expect(files[3].querySelector('.num')).toBeNull() // git counts no lines of a file it does not track
  expect(container.querySelector('[data-diff-lines]')).toBeNull() // no lines until a file is opened
})

it('opening a file asks for its lines, a page at a time, and draws them as git wrote them', async () => {
  const { container, page } = draw()
  const files = [...container.querySelectorAll('.file')] as HTMLButtonElement[]
  await fireEvent.click(files[1])
  expect(page).toHaveBeenCalledWith(expect.any(String), 'main.go', '', 0)
  await waitFor(() => expect(container.querySelector('pre.hunk')).toBeTruthy())
  const shown = [...container.querySelectorAll('pre.hunk .l')]
  expect(shown.map((l) => l.textContent)).toEqual(['@@ -1,3 +1,7 @@', ' package main', '-func main() {}', '+func main() {', ' \\ No newline at end of file'])
  expect(shown[2].classList.contains('del')).toBe(true)
  expect(shown[3].classList.contains('add')).toBe(true)

  await fireEvent.click(within(container).getByText('More (1 / 2)'))
  expect(page).toHaveBeenLastCalledWith(expect.any(String), 'main.go', '', 1)
  await waitFor(() => expect(container.querySelectorAll('pre.hunk').length).toBe(2))
  expect(within(container).queryByText(/^More/)).toBeNull()

  // the file not committed is asked for by where it is
  await fireEvent.click(files[2])
  expect(page).toHaveBeenLastCalledWith(expect.any(String), 'chart.go', 'uncommitted', 0)
  await fireEvent.click(files[2])
  expect(container.querySelector('[data-diff-lines]')).toBeNull()
})

it('a worktree and a base are chosen through note.arrange', async () => {
  const { container, arrange, refresh } = draw()
  const rows = [...container.querySelectorAll('.worktrees .row')] as HTMLButtonElement[]
  await fireEvent.click(rows[2])
  expect(arrange).toHaveBeenLastCalledWith(expect.any(String), { worktree: 'fix-login' })
  await fireEvent.click(rows[1]) // the one shown already: nothing to send
  expect(arrange).toHaveBeenCalledTimes(1)

  await fireEvent.click(within(container).getByTitle('Change the base'))
  const input = within(container).getByRole('textbox', { name: 'Change the base' }) as HTMLInputElement
  expect(input.value).toBe('main')
  await fireEvent.input(input, { target: { value: ' v0.4.0 ' } })
  await fireEvent.keyDown(input, { key: 'Enter' })
  expect(arrange).toHaveBeenLastCalledWith(expect.any(String), { base: 'v0.4.0' })

  await fireEvent.click(within(container).getByRole('button', { name: 'Read git again' }))
  expect(refresh).toHaveBeenCalledTimes(1)
})

it('a note that names its worktree shows no list, and one outside a repository says so', () => {
  const pinned = draw({ pinned: true })
  expect(pinned.container.querySelector('.worktrees')).toBeNull()
  expect(pinned.container.querySelectorAll('.file').length).toBe(4)
  pinned.unmount()

  const none = draw({ worktree: '', base: '', worktrees: [], overlaps: [], files: [] })
  expect(none.container.textContent).toContain('No git worktrees here')
  none.unmount()

  const clean = draw({ files: [] })
  expect(clean.container.textContent).toContain('No changes')
})

it('a window that cannot ask for lines lists the files and opens none', () => {
  const { container } = draw({}, { diff: undefined })
  const files = [...container.querySelectorAll('.file')] as HTMLButtonElement[]
  expect(files.every((f) => f.disabled)).toBe(true)
})
