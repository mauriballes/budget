# Design

How Budget looks, and when to use each part of the identity. It comes from the [brand board](https://ampcode.com/user-content/attachments/fab1dcda41d88c275d526011b02001b17efdf2a11a5011ef5504ac0a56c341a8-Budget-Brand-Identity-Board.png) and [money-state palette](https://ampcode.com/user-content/attachments/c39701807fe6c51a594d34f9ce545f1a23b3ed8f69195ca402a3ea349b65d999-Screenshot-2026-12-18-at-9.02.23-AM.png) of 2026-12-18 (both need an Amp sign-in) and from the app as built.

- Exact color values live in `resources/css/app.css`. This file names tokens and says what they mean; only the contrast table repeats values, so update it with the tokens.
- Screen and layout decisions live in `docs/adr/0007-web-ui-and-e2e.md`, component rules in `resources/js/AGENTS.md`, and general UI rules in the `unslopping-ui` skill. Where the skill disagrees with this file, this file wins.

## Color

Use the Tailwind token classes (`bg-primary`, `text-income`), never a hex value or a stock color such as `text-green-600`.

### Brand

| Color | Token | Use |
|---|---|---|
| Emerald | `--emerald`, `ring` | The logo, app icons, focus rings, and the page-load bar. Never behind or as text |
| Deep emerald | `primary` | The main action, links, the active phone tab, the inbox count |
| Forest | `forest`, `accent-foreground` | Text on mint, and strong fills such as a positive Ready to Assign |
| Mint | `mint`, `accent`, `secondary` | Positive balances and the active sidebar link |
| Slate | `foreground` | Text and the wordmark |
| Soft gray | `background` | The page |
| White | `card`, `popover`, `sidebar` | Surfaces that sit on the page |

### Money and status

| Meaning | Token | Use |
|---|---|---|
| Money in | `income` | Inflow amounts |
| Overspent, negative, past due, error, delete | `destructive` | Text, or text on a 10% tint of the same color |
| Needs attention soon | `warning` | Payments due in the next 7 days, and notices for a secret shown once |
| Transfers, information | `info` | Transfer amounts in an account register, in both directions |
| Zero, secondary, closed | `muted`, `muted-foreground` | Zero balances, dates, hints, closed accounts |

- An outflow is ordinary, so it stays in the text color. A transfer moves your own money, so it is blue and never income green. Red means a balance went below zero or something needs fixing.
- Color never carries the meaning alone. Keep the minus sign, the label, or the heading next to it.
- An Available amount is a pill: mint above zero, muted at zero, red tint below. Use `AvailableBadge`.
- Ready to Assign is a solid block: forest above zero, muted at zero, red below. The board's sample shows a brighter green; the app keeps forest, which the board gives to strong backgrounds.

### Charts

- Money in is `income`. Spending is `foreground` at 80%, because spending is ordinary. Months that are not selected use the same colors, lighter.
- A short vertical mark in `foreground` shows what a bar is compared with: the usual amount or today's target. A line of text above the bars says which.
- Only a negative difference is red. Spending more than usual is not an error, so it stays neutral.
- Every bar starts at zero, and its amount is also written or in its accessible name.

### Contrast

Normal text needs at least 4.5:1, on hover too. The board's emerald, red, orange, and gray fall short as text, so the app uses darker shades of them:

| Token | Board | App | Hardest pair in use |
|---|---|---|---|
| `primary` | `#059669` | `#065f46` | White on a hovered button, 4.8 |
| `destructive` | `#dc2626` | `#b91c1c` | 80% white label on a negative Ready to Assign, 4.6 |
| `warning` | `#d97706` | `#b45309` | Due-payments heading on white, 5.0 |
| `muted-foreground` | `#64748b` | `#56657a` | Zero balance on `muted`, 5.4 |

- Buttons hover to 80% of `primary`, which lightens them. That is why `primary` is darker than the income green `#047857`: with it, hovered buttons drop to 3.8.
- A hovered destructive button passes on white (4.6) but not on the page background (4.4), so keep those buttons in cards and dialogs.
- Emerald on white is 3.8, enough for icons and focus rings (3:1) but not for text.
- Measure any new pair before using it.

## Typography

Inter Variable is the only typeface.

| Role | Classes |
|---|---|
| Wordmark | `font-bold tracking-tight`, through `BrandLogo` |
| Page title | `text-xl font-semibold` |
| Card title | `text-base font-medium`, the `Card.Title` default |
| Body, tables, forms | `text-sm` |
| Secondary detail | `text-xs text-muted-foreground` |

- Bold belongs to the wordmark. Inside the app, use semibold for titles and totals, medium for names and links, and regular for the rest. The board gives titles Bold; the app uses Semibold.
- Amounts use `tabular-nums` and align right in tables.

## Logo

The symbol is a stack of white envelopes with an emerald coin, on an emerald rounded square. The name is always "Budget".

| Version | Where it is |
|---|---|
| Symbol beside the wordmark (primary) | `resources/js/components/brand-logo.svelte` in the app, `docs/brand/logo.svg` everywhere else |
| Symbol | `public/favicon.svg`, the source for every other size |
| App icons | `public/apple-touch-icon.png`, `public/icon-192.png`, `public/icon-512.png` |
| Stacked, for square or narrow spaces | `docs/brand/logo-stacked.svg` |
| Inverse, white for forest and other dark backgrounds | `docs/brand/logo-inverse.svg` |
| Monochrome, for one-color printing | `docs/brand/logo-mono.svg`, `docs/brand/logo-mono-outline.svg` |

- Use `BrandLogo` in the app and set its size with a text class; the symbol scales with the text.
- Do not recolor, stretch, or redraw the symbol. When emerald does not fit, use the inverse or monochrome file.
- The files in `docs/brand/` have transparent backgrounds and the wordmark as Inter Bold outlines, so they need no font. Each SVG has a PNG of the same name for places that do not accept SVG; export it again when the SVG changes. The app does not load them; copy one to `public/` when a screen needs it.
- The inverse and monochrome files are one color with the envelopes or coin cut out, so the background shows through. Use the solid monochrome below 32 px tall, where the outline's lines get too thin.
- The emerald hex is repeated outside the CSS in `favicon.svg`, `logo.svg`, `logo-stacked.svg`, `manifest.json`, and the `theme-color` tag in `resources/views/app.html`. Change them together.

## Shape and layout

- Controls, tables, and notices use `rounded-md`. Cards and dialogs use `rounded-xl`, their component default. Pills and counts use `rounded-full`.
- Separate surfaces with white on soft gray and a thin border. Only the shadcn components bring a shadow, and it stays small.
- Page content is at most `max-w-5xl` wide with `p-4`. Sign-in and invitation cards are `max-w-sm`.
- From `md` up, navigation is a white sidebar. Below it, a bottom tab bar holds the daily pages.

## Icons

Use Lucide, outlined, in the surrounding text color: `size-4` in the sidebar and buttons, `size-5` in the tab bar. Plan is `piggy-bank`, Inbox is `inbox`, Accounts is `landmark`, Reflect is `chart-column`, Year plan is `calendar-range`, Rebalance is `scale`, Settings is `settings`, and Admin is `shield-check`, in every menu.

## Words and formats

- The interface is in English, in short, plain sentences. Buttons name the action: "Sign in", "Move money".
- Money reads `1,234.50 BOB`, through `formatMoney`. Drop the currency only where a heading or row already shows it.
- Dates read "Dec 30, 2026", through `fullDayLabel`. Months read "December 2026", through `monthLabel`, or "Dec 2026", through `shortMonthLabel`, where twelve of them share a screen.

## Dark mode

Not designed. `app.css` has shadcn's dark tokens with emerald accents, but nothing turns them on. Design them before shipping a switch.
