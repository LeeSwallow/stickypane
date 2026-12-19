<script lang="ts">
  // One note on the board (03 §3.6–3.8, 10 §10.1): its frame, its header
  // (the design system's NoteHeader: a way back when zoomed, the title with
  // rename, the changed dot, the link, the summary, a book's pages, the
  // width as a fraction, pin, ⋯ with zoom, colour and the editor, close)
  // and its body, which the shape draws. The bottom edge drags the height
  // (rows), the right edge the width (it lands on the nearest fraction).
  // Everything it does goes through the board context, so the same frame
  // works zoomed, on a canvas or alone. free: the canvas or a torn-off
  // note's window sizes it, so it fills its box and has no edges or width
  // steps of the grid's.
  import './tokens.css'
  import NoteFrame from '../lib/doodle/NoteFrame.svelte'
  import { look } from '../lib/doodle/look.svelte'
  import { NOTE_NAMES } from '../lib/theme/palette'
  import Badge from '../lib/ui/Badge.svelte'
  import IconButton from '../lib/ui/IconButton.svelte'
  import NoteHeader from '../lib/ui/NoteHeader.svelte'
  import type { MenuItem } from '../lib/ui/menu'
  import { tr } from '../i18n'
  import Shape from '../shapes/Shape.svelte'
  import { noteHex, useBoard } from './context'
  import { HeightDrag, heightOfRows, sizeShown, WidthDrag, type Fraction } from './layout'
  import { ColumnDrag, sizeOnColumns } from './columns'
  import { columnSteps } from '../lib/sizes'
  import type { Note } from './model'
  import { manageItems, type Manage } from './manage'
  import { follow, MOVED } from './pointer'

  let {
    note,
    zoomed = false,
    small = false,
    narrow = false,
    free = false,
    titled = true,
    width = 1200,
    columns = 0,
  }: {
    note: Note
    zoomed?: boolean
    small?: boolean
    narrow?: boolean
    /** sized from outside (the canvas, a torn-off window): fills its box */
    free?: boolean
    /** false: the window names the note (torn off), so its head does not */
    titled?: boolean
    /** the board's width in px: what a fraction is a fraction of */
    width?: number
    /** the grid's columns (the board's `columns` as this width draws it), or 0 when the sizes decide */
    columns?: number
  } = $props()
  const board = useBoard()

  const pages = $derived(note.pages ?? [])
  const page = $derived(pages.length ? board.pageOf(note.name, pages.length) : 0)
  const shown = $derived(pages.length ? pages[page] : note)
  // a book shows every page, one after another, unless it is set to one
  // at a time (paging: single), as on the terminal
  const single = $derived(note.paging === 'single')
  const every = $derived(pages.length > 1 && !single)
  // a worktree's book: the state the board worked out, as a badge
  const tone = { open: 'good', running: 'accent', waiting: 'warn', closed: 'neutral' } as const
  const color = $derived(noteHex(note.color, look.palette))
  const changed = $derived(board.changed(note) || pages.some((p) => board.changed(p)))
  // a note that cannot be read can only be zoomed and closed (10 §10.1)
  const readable = $derived(!note.error)
  const size = $derived(columns > 0 ? sizeOnColumns(note, columns) : sizeShown(note.size, width))
  const steps = $derived(columns > 0 ? columnSteps(columns) : undefined)

  // the height being dragged, in px; null when not dragging
  let dragH: number | null = $state(null)
  // the width being dragged, in px, and the fraction it lands on
  let dragW: number | null = $state(null)
  let landing: Fraction | null = $state(null)
  let body: HTMLElement | undefined = $state()
  // torn off, the head floats over the corner (NoteHeader): the shape starts at the top
  const flush = $derived(!titled && pages.length < 2)
  const fixed = $derived(zoomed || free ? null : (dragH ?? heightOfRows(note.rows)))

  let colours = $state(false)

  // the ⋯ items that act on the note as a whole, with the terminal's keys
  const manageItem = $derived<Record<Manage, MenuItem>>({
    run: { id: 'run', label: $tr('note.run'), icon: 'run' },
    send: { id: 'send', label: $tr('note.send'), icon: 'send' },
    move: { id: 'move', label: $tr('note.move'), icon: 'tab' },
    archive: { id: 'archive', label: $tr('note.archive'), icon: 'archive', shortcut: 'x' },
    trash: { id: 'trash', label: $tr('note.trash'), icon: 'trash', shortcut: 'D', danger: true },
  })

  const menu = $derived<MenuItem[]>([
    ...(zoomed || board.putBack ? [] : [{ id: 'zoom', label: $tr('note.zoom'), icon: 'zoom' as const, shortcut: '↵' }]),
    ...(board.putBack ? [{ id: 'putBack', label: $tr('note.putBack'), icon: 'restore' as const }] : []),
    // the header's ↗ hides on a narrow note; ⋯ always has it
    ...(board.tear ? [{ id: 'tear', label: $tr('ui.tearOff'), icon: 'tear-off' as const }] : []),
    ...(readable ? [{ id: 'color', label: $tr('note.color') }] : []),
    ...(readable && pages.length > 1 ? [{ id: 'paging', label: $tr(single ? 'note.pagingAll' : 'note.pagingSingle'), shortcut: 'v' }] : []),
    ...(pages.length && board.addPage ? [{ id: 'addPage', label: $tr('note.addPage'), icon: 'plus' as const }] : []),
    ...(readable && !pages.length && board.edit ? [{ id: 'edit', label: $tr('note.openInEditor'), icon: 'edit-external' as const, shortcut: 'E' }] : []),
    ...(readable && board.layoutItems ? board.layoutItems(note) : []),
    ...(board.manage ? [{ kind: 'separator' as const, id: 'sep-manage' }, ...manageItems(note).map((m) => manageItem[m])] : []),
  ])

  function choose(id: string) {
    if (id === 'zoom') board.zoom(note.name)
    else if (id === 'color') colours = !colours
    else if (id === 'paging') board.arrange(note.name, { paging: single ? '' : 'single' })
    else if (id === 'edit') board.edit?.(note.name)
    else if (id === 'putBack') board.putBack?.(note.name)
    else if (id === 'tear') board.tear?.(note.name)
    else if (id === 'addPage') board.addPage?.(note.name)
    else if (id in manageItem) board.manage?.(note, id as Manage)
    else board.layoutAct?.(note, id)
  }

  /**
   * drag follows a pointer on an edge until it is let go (save) or taken
   * away (cancel: the system took the pointer, keep what it had).
   */
  function drag(e: PointerEvent, move: (m: PointerEvent) => void, done: (save: boolean) => void) {
    if (e.button !== 0) return
    e.preventDefault()
    e.stopPropagation()
    // a press that does not move (a click, half a double-click) saves nothing
    let went = false
    follow(
      e,
      (m) => {
        went ||= Math.hypot(m.clientX - e.clientX, m.clientY - e.clientY) >= MOVED
        if (went) move(m)
      },
      (save) => done(save && went),
    )
  }

  function startHeight(e: PointerEvent) {
    if (!body) return
    const d = new HeightDrag(body.clientHeight, e.clientY, note.rows)
    drag(
      e,
      (m) => (dragH = d.move(m.clientY)),
      (save) => {
        dragH = null
        const rows = save ? d.release() : d.cancel()
        if (rows !== null) board.arrange(note.name, { rows })
      },
    )
  }

  // the drag starts from the width the note asks for, not the width its
  // row stretched it to (layout.ts WidthDrag)
  function startWidth(e: PointerEvent) {
    const d = columns > 0 ? new ColumnDrag(note, columns, width, e.clientX) : new WidthDrag(note.size, width, e.clientX)
    drag(
      e,
      (m) => {
        const at = d.move(m.clientX)
        dragW = at.px
        landing = at.landing
      },
      (save) => {
        dragW = null
        landing = null
        const to = save ? d.release() : d.cancel()
        if (to) board.arrange(note.name, { size: to })
      },
    )
  }

  // showing every page, turning one brings it into view; the first
  // drawing scrolls nothing
  let turned = 0
  $effect(() => {
    if (page === turned) return
    turned = page
    if (every) body?.querySelector(`[data-page="${page}"]`)?.scrollIntoView?.({ block: 'nearest' })
  })

  // a double-click on the note (not on its controls or its title) zooms it
  function dbl(e: MouseEvent) {
    const t = e.target as HTMLElement
    if (zoomed || board.putBack || t.closest('button, input, a, select, .edge, .title')) return
    board.zoom(note.name)
  }
</script>

<!-- svelte-ignore a11y_no_noninteractive_tabindex a11y_no_static_element_interactions -->
<div
  class="frame"
  class:zoomed
  class:free
  class:small
  class:sizing={dragW !== null}
  style:width={dragW !== null ? `${dragW}px` : null}
  data-frame={note.name}
  tabindex="0"
  role="group"
  aria-label={note.title}
  ondblclick={dbl}
  onfocusin={() => board.seen(shown.name)}
  onpointerenter={() => board.seen(shown.name)}
>
  <!-- a torn-off note's window bar is its tape: one strip, not two -->
  <NoteFrame {color} id={note.name} taped={titled}>
    <NoteHeader
      title={note.title}
      {color}
      summary={shown.summary}
      updated={changed}
      {size}
      {steps}
      pinned={note.pinned}
      linked={note.linked ? (note.target ?? '') : undefined}
      editable={readable}
      book={pages.length > 1
        ? {
            page: page + 1,
            total: pages.length,
            onprev: () => board.flip(note.name, -1),
            onnext: () => board.flip(note.name, 1),
            names: pages.map((p) => p.title),
            onpage: (i) => board.flip(note.name, 0, i),
          }
        : undefined}
      {menu}
      sizable={!free}
      {titled}
      onsize={(s) => board.arrange(note.name, { size: s })}
      onpin={(on) => board.arrange(note.name, { pin: on })}
      ontearoff={board.tear ? () => board.tear?.(note.name) : undefined}
      onrename={(title) => board.arrange(note.name, { title })}
      onmenu={choose}
      onclose={board.putBack ? () => board.putBack?.(note.name) : () => board.arrange(note.name, { open: false })}
    >
      {#snippet lead()}
        {#if zoomed && board.canBack()}
          <IconButton icon="back" size="sm" label={$tr('board.back')} shortcut="Esc" align="start" onclick={() => board.back()} />
        {/if}
        {#if note.icon}<span class="icon" aria-hidden="true">{note.icon}</span>{/if}
        {#if note.state}<Badge tone={tone[note.state]}>{$tr(`state.${note.state}`, { n: note.waiting ?? 0 })}</Badge>{/if}
      {/snippet}
    </NoteHeader>
    {#if colours && readable}
      <div class="swatches" role="menu" aria-label={$tr('note.color')}>
        {#each NOTE_NAMES as c (c)}
          <button
            class="swatch"
            role="menuitemradio"
            aria-checked={note.color === c}
            style:--swatch={noteHex(c, look.palette)}
            title={$tr(`note.color.${c}`)}
            aria-label={$tr(`note.color.${c}`)}
            onclick={() => {
              colours = false
              board.arrange(note.name, { color: c })
            }}
          ></button>
        {/each}
      </div>
    {/if}
    <div class="body" bind:this={body} class:flush data-shape-body class:fixed={fixed !== null} style:height={fixed !== null ? `${fixed}px` : null}>
      {#if every}
        {#each pages as p, i (p.name)}
          <section class="page" data-page={i}>
            <h4 class="rule" class:at={i === page}>{p.title}</h4>
            <Shape note={p} narrow={narrow || small} />
          </section>
        {/each}
      {:else}
        {#key shown.name}
          <Shape note={shown} narrow={narrow || small} />
        {/key}
      {/if}
    </div>
  </NoteFrame>
  <!-- the edges lie on the border drawn, half in and half out of it (#66) -->
  {#if !zoomed && !free && readable}
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div class="edge" title={$tr('note.height')} onpointerdown={startHeight} ondblclick={() => board.arrange(note.name, { rows: 0 })}></div>
    {#if !narrow}
      <!-- svelte-ignore a11y_no_static_element_interactions -->
      <div class="edge side" title={$tr('note.width')} onpointerdown={startWidth}></div>
    {/if}
  {/if}
  {#if landing}<span class="landing" role="status" aria-label={$tr('ui.size.now', { size: landing === '1' ? $tr('ui.size.whole') : $tr('ui.size.share', { size: landing }) })}>{landing === '1' ? $tr('ui.size.full') : landing}</span>{/if}
</div>

<style>
  .frame {
    position: relative;
    outline: none;
    border-radius: var(--radius-sm);
  }
  .frame:focus-visible {
    box-shadow: 0 0 0 var(--focus-width) var(--focus);
  }
  .frame.sizing {
    z-index: var(--z-ring);
  }
  .frame.zoomed,
  .frame.free {
    height: 100%;
  }
  .frame.zoomed :global(.note),
  .frame.free :global(.note) {
    height: 100%;
    box-sizing: border-box;
    display: flex;
    flex-direction: column;
  }
  .frame.zoomed :global(.note > .body),
  .frame.free :global(.note > .body) {
    display: flex;
    flex-direction: column;
    min-height: 0;
    flex: 1;
  }
  .icon {
    flex: none;
    color: var(--ink-3);
    font: var(--weight-body-md) var(--text-body-md) / 1 var(--font-body);
  }
  .swatches {
    display: flex;
    gap: var(--space-2);
    margin: var(--space-1) 0 var(--space-2);
  }
  .swatch {
    width: var(--control-sm);
    height: var(--control-sm);
    padding: 0;
    border: var(--stroke-hairline) solid var(--line);
    border-radius: 50%;
    background: var(--swatch);
    cursor: pointer;
  }
  .swatch[aria-checked='true'] {
    box-shadow: 0 0 0 var(--focus-offset) var(--paper), 0 0 0 calc(var(--focus-offset) + var(--stroke-emphasis)) var(--swatch);
  }
  .swatch:focus-visible {
    outline: var(--focus-width) solid var(--focus);
    outline-offset: var(--focus-offset);
  }
  .body {
    margin-top: var(--space-2);
  }
  .body.flush {
    margin-top: 0;
  }
  .body.fixed {
    overflow: auto;
  }
  /* every page of a book, one after another: each under a rule with its
     name, the page the view is on in the accent (the terminal's book) */
  .page + .page {
    margin-top: var(--space-3);
  }
  .rule {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    margin: 0 0 var(--space-2);
    color: var(--ink-3);
    font: 600 var(--text-body-xs) / 1 var(--font-body);
  }
  .rule::after {
    content: '';
    flex: 1;
    border-top: var(--stroke-hairline) solid var(--line);
  }
  .rule.at {
    color: var(--accent-text);
  }
  .zoomed .body,
  .free .body {
    flex: 1;
    min-height: 0;
    overflow: auto;
  }
  /* the edges: 12px across, centred on the border; a short mark shows on
     the note's hover, the whole border on the edge's */
  .edge {
    position: absolute;
    z-index: 1;
    left: 0;
    right: 0;
    bottom: calc(var(--edge-hit) / -2);
    height: var(--edge-hit);
    cursor: ns-resize;
    touch-action: none;
  }
  .edge.side {
    left: auto;
    top: 0;
    bottom: 0;
    right: calc(var(--edge-hit) / -2);
    width: var(--edge-hit);
    height: auto;
    cursor: ew-resize;
  }
  .edge::after {
    content: '';
    position: absolute;
    left: calc(50% - var(--edge-mark) / 2);
    top: calc((var(--edge-hit) - var(--edge-line)) / 2);
    width: var(--edge-mark);
    height: var(--edge-line);
    border-radius: 1px;
    background: var(--ink-3);
    opacity: 0;
  }
  .edge.side::after {
    left: calc((var(--edge-hit) - var(--edge-line)) / 2);
    top: calc(50% - var(--edge-mark) / 2);
    width: var(--edge-line);
    height: var(--edge-mark);
  }
  .frame:hover > .edge::after {
    opacity: 0.6;
  }
  .frame > .edge:hover::after,
  .frame.sizing > .edge.side::after {
    opacity: 1;
    background: var(--accent);
  }
  .landing {
    position: absolute;
    top: var(--space-2);
    right: var(--space-2);
    z-index: var(--z-tooltip);
    padding: var(--space-1) var(--space-2);
    border-radius: var(--radius-sm);
    background: var(--tip);
    color: var(--tip-ink);
    font: var(--weight-mono-md) var(--text-mono-md) / var(--leading-mono-md) var(--font-mono);
    pointer-events: none;
  }
</style>
