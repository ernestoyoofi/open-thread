# Open Thread design direction

Reading this as: an anonymous microblog for students and casual writers, using a monochrome palette and a modern social feed rhythm. Dials: ENERGY 2 / RHYTHM 2 / MOTION 2.

The brief asked for a feed that feels as immediate as X or Threads. Open Thread borrows that rhythm (avatar, name, text, photos, reply action, sticky header, pill buttons) and drops the rest: no reposts, no likes, no search, no follower counts.

## Identity

- **Wordmark:** `open/thread` set in Geist Bold with tight tracking and a monochrome slash. It is a typographic placeholder, not a final logo.
- **Palette:** strictly monochrome. Light mode uses an off-white page (`#FAFAFA`), white surface (`#FFFFFF`), near-black ink (`#0A0A0A`), gray muted text (`#666666`), and `#E4E4E7` hairlines. Dark mode flips it: near-black page (`#0A0A0A`), raised surface (`#141414`), off-white ink (`#FAFAFA`), gray muted text (`#A1A1AA`), and `#27272A` hairlines. Primary actions use the ink color as their fill, so the interface reads as black and white in both modes. All text combinations pass AA contrast.
- **Typography:** Geist for everything, from headings and thread text to buttons and metadata. The owner asked for Geist specifically, and its neutral grotesk gives the modern social feel while staying readable for long posts and small controls. Thread text stays at 16 to 20 px with relaxed line height. Geist Mono is used for character counters and small numeric details.
- **Thread line:** a thin vertical rule runs through replies, sitting under the avatars. It is the one repeated graphic gesture and it shows what belongs to what without boxing every reply into a card.
- **Shape:** primary and secondary buttons are pills, inputs and composer panels use 16 px radii, photo groups use 16 px, avatars stay round. Shadow is reserved for small floating controls such as the photo remove button.

## Layout

- Desktop at 1280 px and wider: left navigation (240 px), center column (up to 640 px), right context panel (308 px).
- Tablet and small laptop: left navigation and center column; the context panel moves out of the way.
- Mobile: sticky top wordmark bar, single feed column, fixed bottom navigation with Home, New, and Yours.
- Feed and thread headers are sticky with a solid paper background, so navigation stays close while scrolling without layering effects behind text.
- Feeds are rows separated by hairlines on paper, not floating cards. This keeps the eye on the writing and avoids shadow noise.
- One focal point per screen: the composer on Home, the thread body on Thread.

## Motion

Framer Motion is used for four jobs only: feed rows entering and leaving, composer photo previews appearing and leaving, inline edit and confirm panels expanding, and the active feed-tab underline sliding. Durations stay between 0.15 s and 0.25 s. `MotionConfig reducedMotion="user"` and the CSS reduced-motion rule stop non-essential motion.

## States

- Loading: branded status line or reserved skeleton rows. No fake content or shimmer colors outside the monochrome scale.
- Empty: specific copy for the all feed, the personal feed, and the reply list.
- Error: inline message plus a Retry action; the composer keeps the draft so nothing is lost.
- Dark mode: a real toggle in the navigation footer on desktop and in the top bar on mobile, persisted in `localStorage`.

## Copy rules

Plain sentences, sentence case buttons, no marketing claims, no invented numbers or testimonials, and no em dashes.
