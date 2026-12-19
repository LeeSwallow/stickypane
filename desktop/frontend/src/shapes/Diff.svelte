<script lang="ts" module>
  import type { DiffPR } from './data'

  // the file each diff note has open, so that zooming a note, which draws
  // it anew, keeps the file the person was reading
  const opened = new Map<string, string>()
  // the pull request asked for, by note and worktree: a note drawn twice
  // (on the board and zoomed) asks gh once
  const asking = new Map<string, Promise<DiffPR | null>>()
</script>

<script lang="ts">
  // A diff note (10 §10.4): what the git worktrees changed, as the
  // terminal's diff book shows it. The list comes with the board (the
  // worktrees, the files two of them changed, the chosen one's files);
  // a file's lines are asked for when it is opened, a page at a time
  // (diff.page). Choosing a worktree or a base is note.arrange, kept
  // where the terminal's enter and b keep it. Nothing here reads git or
  // counts anything.
  import { untrack } from 'svelte'
  import { useBoard } from '../board/context'
  import type { Note } from '../board/model'
  import { tr } from '../i18n'
  import IconButton from '../lib/ui/IconButton.svelte'
  import { errorText, logged } from '../services/errors'
  import { dataOf, type DiffData, type DiffFile, type DiffPage, type DiffWorktree } from './data'

  let { note }: { note: Note } = $props()
  const board = useBoard()
  const none: DiffData = { worktree: '', base: '', pinned: false, worktrees: [], overlaps: [], files: [] }
  const data = $derived({ ...none, ...dataOf<DiffData>(note.data, none) })

  const keyOf = (f: DiffFile) => `${f.where ?? ''}:${f.path}`
  /** the file whose lines are shown, by keyOf; "" for none */
  let open = $state(untrack(() => opened.get(note.name) ?? ''))
  $effect(() => {
    if (open) opened.set(note.name, open)
    else opened.delete(note.name)
  })
  let pages = $state<DiffPage[]>([])
  let loading = $state(false)
  let failed = $state('')
  let asked = 0

  async function read(f: DiffFile, page: number) {
    if (!board.diff) return
    const mine = ++asked
    loading = true
    failed = ''
    try {
      const got = await board.diff.page(note.name, f.path, f.where ?? '', page)
      if (mine !== asked) return
      pages = page === 0 ? [got] : [...pages, got]
    } catch (e) {
      if (mine !== asked) return
      failed = errorText(e)
    } finally {
      if (mine === asked) loading = false
    }
  }

  function toggle(f: DiffFile) {
    const k = keyOf(f)
    if (open === k) {
      open = ''
      pages = []
      asked++
      return
    }
    open = k
    pages = []
    void read(f, 0)
  }

  // what git said changed: the lines shown are read again, and a file
  // that is no longer listed closes
  let listed = ''
  $effect(() => {
    const now = JSON.stringify([data.worktree, data.base, data.files])
    if (now === listed) return
    listed = now
    if (!open) return
    const f = data.files.find((x) => keyOf(x) === open)
    if (f) void read(f, 0)
    else {
      open = ''
      pages = []
    }
  })

  // the pull request of the worktree shown, asked once for each
  let pr = $state<DiffPR | null>(null)
  let prOf = ''
  $effect(() => {
    const w = data.worktree
    if (w === prOf) return
    prOf = w
    pr = null
    if (!w || !board.diff) return
    const key = `${note.name}\n${w}`
    if (!asking.has(key)) asking.set(key, board.diff.pr(note.name))
    asking.get(key)!.then(
      (got) => {
        if (prOf === w) pr = got
      },
      (e) => {
        asking.delete(key) // asked again the next time it is drawn
        logged('diff.pr')(e)
      },
    )
  })

  let editing = $state(false)
  let draft = $state('')
  function editBase() {
    draft = data.base
    editing = true
  }
  function saveBase() {
    if (!editing) return
    editing = false
    const to = draft.trim()
    if (to !== data.base) void board.arrange(note.name, { base: to })
  }

  const counts = (w: DiffWorktree) => (w.files === 1 ? $tr('diff.file') : $tr('diff.files', { n: w.files }))
  const last = $derived(pages[pages.length - 1])
  const shown = $derived(data.files.find((f) => keyOf(f) === open))
</script>

<div class="diff">
  {#if data.error}<p class="note bad" role="alert">{data.error}</p>{/if}

  {#if !data.pinned}
    {#if data.worktrees.length}
      <ul class="worktrees" aria-label={$tr('diff.worktrees')}>
        {#each data.worktrees as w (w.name)}
          <li>
            <button
              type="button"
              class="row"
              class:chosen={w.name === data.worktree}
              aria-pressed={w.name === data.worktree}
              disabled={w.closed}
              onclick={() => w.name !== data.worktree && board.arrange(note.name, { worktree: w.name })}
            >
              <span class="name">{w.name}</span>
              {#if w.current}<span class="tag">{$tr('diff.current')}</span>{/if}
              <span class="grow"></span>
              {#if w.closed}
                <span class="faint">{$tr('diff.closed')}</span>
              {:else if w.error}
                <span class="faint bad">{w.error}</span>
              {:else if !w.base}
                {#if w.pending}<span class="tag">{$tr('diff.pending', { n: w.pending })}</span>{/if}
                <span class="faint">{$tr('diff.noBase')}</span>
              {:else}
                {#if w.pending}<span class="tag">{$tr('diff.pending', { n: w.pending })}</span>{/if}
                <span class="faint">{counts(w)}</span>
                <span class="num"><b class="add">+{w.add}</b> <b class="del">−{w.del}</b></span>
              {/if}
            </button>
          </li>
        {/each}
      </ul>
    {:else}
      <p class="note">{$tr('diff.noWorktrees')}</p>
    {/if}
  {/if}

  {#each data.overlaps as o (o.path)}
    <p class="overlap">
      <span class="path">⚠ {o.path}</span>
      <span class="faint">{$tr('diff.overlap', { by: o.by.join(' · ') })}</span>
    </p>
  {/each}

  {#if data.worktrees.length}
    <div class="bar">
      {#if editing}
        <label class="base">
          <span class="faint">{$tr('diff.base')}</span>
          <!-- svelte-ignore a11y_autofocus -->
          <input
            class="edit"
            bind:value={draft}
            autofocus
            placeholder={$tr('diff.baseHint')}
            aria-label={$tr('diff.baseEdit')}
            onkeydown={(e) => {
              e.stopPropagation()
              if (e.key === 'Enter') saveBase()
              if (e.key === 'Escape') editing = false
            }}
            onblur={saveBase}
          />
        </label>
      {:else}
        <button type="button" class="base" title={$tr('diff.baseEdit')} onclick={editBase}>
          <span class="faint">{$tr('diff.base')}</span>
          <span class="mono">{data.base || $tr('diff.noBase')}</span>
        </button>
      {/if}
      {#if pr}<span class="pr faint" title={pr.url}>{$tr(`diff.pr.${pr.state.toLowerCase()}`)} · {pr.title}</span>{/if}
      <span class="grow"></span>
      {#if board.diff}
        <IconButton icon="refresh" size="sm" label={$tr('diff.refresh')} align="end" onclick={() => board.diff?.refresh()} />
      {/if}
    </div>
  {/if}

  {#if data.worktree}
    {#if data.files.length}
      <ul class="files">
        {#each data.files as f (keyOf(f))}
          {@const k = keyOf(f)}
          <li>
            <button type="button" class="row file" aria-expanded={open === k} disabled={!board.diff} onclick={() => toggle(f)}>
              <span class="status s-{f.status}" title={$tr(`diff.status.${f.status}`)}>{f.status}</span>
              <span class="path">{f.old ? `${f.old} → ${f.path}` : f.path}</span>
              {#if f.where}<span class="tag">{$tr(`diff.where.${f.where}`)}</span>{/if}
              <span class="grow"></span>
              {#if f.binary}
                <span class="faint">{$tr('diff.binary')}</span>
              {:else if f.where !== 'untracked'}
                <span class="num"><b class="add">+{f.add}</b> <b class="del">−{f.del}</b></span>
              {/if}
            </button>
            {#if open === k}
              <div class="lines" data-diff-lines>
                {#if pages[0]?.oldMode && pages[0]?.newMode}
                  <p class="note">{$tr('diff.mode', { old: pages[0].oldMode, new: pages[0].newMode })}</p>
                {/if}
                {#if pages[0]?.binary && !pages[0].hunks.length}<p class="note">{$tr('diff.binary')}</p>{/if}
                {#each pages as p (p.page)}
                  {#each p.hunks as h, i (i)}
                    <pre class="hunk" aria-label={shown?.path}><span class="l head">{h.header}</span>{#each h.lines as l, j (j)}<span
                          class="l"
                          class:add={l.op === '+'}
                          class:del={l.op === '-'}
                          class:meta={l.op === '\\'}><i aria-hidden="true">{l.op === '\\' ? ' ' : l.op}</i>{l.op === '\\' ? `\\ ${l.text}` : l.text}</span>{/each}</pre>
                  {/each}
                {/each}
                {#if failed}<p class="note bad" role="alert">{$tr('diff.failed', { error: failed })}</p>{/if}
                {#if loading}
                  <p class="note">{$tr('diff.loading')}</p>
                {:else if last && last.page + 1 < last.pages && shown}
                  <button type="button" class="more" onclick={() => read(shown, last.page + 1)}>
                    {$tr('diff.more', { n: last.page + 1, total: last.pages })}
                  </button>
                {:else if last?.cut}
                  <p class="note">{$tr('diff.cut')}</p>
                {/if}
              </div>
            {/if}
          </li>
        {/each}
      </ul>
    {:else}
      <p class="note">{$tr('diff.none')}</p>
    {/if}
  {/if}
</div>

<style>
  .diff {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    min-width: 0;
    font: var(--weight-body-sm) var(--text-body-sm) / var(--leading-body-sm) var(--font-body);
    color: var(--ink);
  }
  ul {
    margin: 0;
    padding: 0;
    list-style: none;
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
  }
  li {
    min-width: 0;
  }
  .row {
    display: flex;
    align-items: baseline;
    gap: var(--space-2);
    width: 100%;
    min-width: 0;
    box-sizing: border-box;
    padding: var(--space-1) var(--space-2);
    border: var(--stroke-hairline) solid transparent;
    border-radius: var(--radius-sm);
    background: none;
    color: inherit;
    font: inherit;
    text-align: left;
    cursor: pointer;
  }
  .row:hover:not(:disabled) {
    background: var(--surface-sunk);
  }
  .row:focus-visible,
  .base:focus-visible,
  .more:focus-visible {
    outline: var(--focus-width) solid var(--focus);
    outline-offset: var(--focus-offset);
  }
  .row:disabled {
    cursor: default;
  }
  .row.chosen {
    border-color: var(--line);
    background: var(--surface-sunk);
  }
  .row.chosen .name {
    font-weight: 700;
  }
  .row[aria-expanded='true'] {
    background: var(--surface-sunk);
  }
  .name,
  .path {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .path,
  .mono,
  .num,
  .status {
    font: var(--weight-mono-sm) var(--text-mono-sm) / var(--leading-body-sm) var(--font-mono);
    font-variant-numeric: tabular-nums;
  }
  .grow {
    flex: 1;
  }
  .faint,
  .note {
    color: var(--pencil);
  }
  .faint,
  .num,
  .tag {
    flex: none;
    white-space: nowrap;
  }
  .note {
    margin: 0;
  }
  .bad {
    color: var(--danger-text, var(--bad));
  }
  .tag {
    padding: 0 var(--space-1);
    border-radius: var(--radius-pill);
    background: var(--surface-sunk);
    color: var(--ink-2);
    font-size: var(--text-body-xs);
  }
  .row.chosen .tag,
  .row[aria-expanded='true'] .tag {
    background: var(--surface);
  }
  .num b {
    font-weight: inherit;
  }
  .add {
    color: var(--good-text, var(--good));
  }
  .del {
    color: var(--danger-text, var(--bad));
  }
  .status {
    flex: none;
    width: 1.2em;
    text-align: center;
    color: var(--ink-2);
  }
  .status.s-A {
    color: var(--good-text, var(--good));
  }
  .status.s-D {
    color: var(--danger-text, var(--bad));
  }
  .overlap {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 0 var(--space-2);
    margin: 0;
    padding: 0 var(--space-2);
  }
  .overlap .path {
    color: var(--warn-text, var(--warn));
  }
  .bar {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
    padding: 0 0 0 var(--space-2);
    border-top: var(--stroke-hairline) solid var(--line);
    padding-top: var(--space-1);
  }
  .base {
    display: inline-flex;
    align-items: baseline;
    gap: var(--space-1);
    min-width: 0;
    padding: 2px var(--space-1);
    margin-left: calc(var(--space-1) * -1);
    border: 0;
    border-radius: var(--radius-sm);
    background: none;
    color: inherit;
    font: inherit;
    cursor: pointer;
  }
  button.base:hover {
    background: var(--surface-sunk);
  }
  label.base {
    flex: 1;
    cursor: default;
  }
  .edit {
    flex: 1;
    min-width: 0;
    padding: 0 var(--space-1);
    color: var(--ink);
    background: var(--surface);
    border: var(--stroke-hairline) solid var(--focus);
    border-radius: var(--radius-sm);
    outline: none;
    font: var(--weight-mono-sm) var(--text-mono-sm) / var(--leading-body-sm) var(--font-mono);
  }
  .pr {
    min-width: 0;
    flex: 0 1 auto;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .lines {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    margin: var(--space-1) 0 var(--space-2);
    min-width: 0;
  }
  .hunk {
    margin: 0;
    min-width: 0;
    border: var(--stroke-hairline) solid var(--line);
    border-radius: var(--radius-sm);
    overflow: hidden;
    font: var(--weight-mono-sm) var(--text-mono-sm) / var(--leading-mono-md, 1.5) var(--font-mono);
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    tab-size: 4;
  }
  .l {
    display: block;
    padding: 0 var(--space-2) 0 calc(var(--space-2) + 1.5ch);
    text-indent: -1.5ch;
  }
  .l i {
    display: inline-block;
    width: 1.5ch;
    text-indent: 0;
    font-style: normal;
    color: var(--ink-3);
    user-select: none;
  }
  .l.head {
    padding-left: var(--space-2);
    text-indent: 0;
    background: var(--surface-sunk);
    color: var(--ink-2);
  }
  .l.add {
    background: var(--good-wash);
    color: var(--good-text, var(--good));
  }
  .l.del {
    background: var(--danger-wash);
    color: var(--danger-text, var(--bad));
  }
  .l.add i,
  .l.del i {
    color: inherit;
  }
  .l.meta {
    color: var(--pencil);
  }
  .more {
    align-self: flex-start;
    padding: var(--space-1) var(--space-2);
    border: var(--stroke-hairline) solid var(--line);
    border-radius: var(--radius-sm);
    background: var(--surface);
    color: var(--ink-2);
    font: inherit;
    cursor: pointer;
  }
  .more:hover {
    background: var(--surface-sunk);
  }
</style>
