`longList` draws only the rows of a long list that are near the screen, so a thousand rows cost about the same as fifty.

```tsx
const panel = useRef<HTMLDivElement>(null);

<div ref={panel} className="scrolls">
  <LongList className="songs" rows={songs} rowId={idOf} hasControls={hasButtons} scroller={panel}>
    {(song, place) => <SongRow song={song} place={place} />}
  </LongList>
</div>;
```

`scroller` is the element that scrolls. A row draws one `<li>` and spreads `place` on it: that carries its id, and its number and the length of the whole list for a screen reader. Keep `rowId` and `hasControls` outside the component, so they stay the same from one draw to the next.

## Why it works this way

- The rows it skips become one empty `<li>`, as tall as they were. A row that was never drawn counts as tall as the average of the first ones.
- It draws 1600 px more above and below what is seen, about two or three phone screens. With 400 px, a fast scroll on a slow processor showed an empty band.
- Everything stays in the normal flow of the page, and nothing here sets a scroll position. The browser then keeps what a person reads in its place when something above it changes. A script that sets the position fights with a finger that still flicks on a phone.
- A Safari older than 2026 has no scroll anchoring, so there the list moves when a row above turns out taller than guessed. Going up through rows never drawn before, it can jump by about 80 px at a step.
- After a leap to a place where nothing was drawn, such as with the End key, the browser holds the whole list and not a row. A row that grows above would then push the page down, each time. So the list switches `overflow-anchor` off and on once, after it has drawn the rows there, and the browser holds a row again. jsdom has no layout, so check a change here in a real browser: press End, and let rows above grow.
- The place in the list is read from the first row on the screen, never from pixels alone. Rows that leave above, or a window that changes width, change every pixel below them. The row being read stays.
- The browser must never choose an empty strip as the thing to keep in place, because a strip changes its height all the time.
- A strip is known by the row above it. React then never moves a row that stays. A moved row loses the focus for a moment, and the browser scrolls to it while the strips have no height yet.
- Some rows stay in the page wherever the person is: the one with the focus and the one after it, so the focus always has a place to go. Of the rows with controls, the first, the last and the nearest ones stay too, because Tab only reaches what is in the page.
- The browser's "find in page" sees only the rows that are drawn.

## Must not

- Know what a row shows, or that it is a song.
- Set a scroll position, or place a row with `position: absolute`: both switch off the browser's own place keeping.
- Move the focus: the row that leaves decides where it goes.
