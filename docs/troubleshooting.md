# Troubleshooting

Diagnose blank text, invalid color or dimension errors, font loading failures, and SVG parsing errors when generating Open Graph cards.

| Symptom | Cause | Fix |
| --- | --- | --- |
| Text does not appear in rendered PNGs | `WithoutBundledFonts()` was set and no custom or system fonts were loaded. | Omit `WithoutBundledFonts()`, pass TTF/OTF bytes with `WithFontData`, or opt into `WithSystemFonts()`. |
| `ogimage.ErrInvalidColor` | A `Theme` setter received a color outside `#RGB` or `#RRGGBB` hex syntax. | Pass a 3- or 6-digit hex color with a leading `#`, such as `#0f172a` or `#fff`. |
| `ogimage.ErrInvalidDimensions` or `ErrDimensionsTooLarge` | Width or height was zero or negative, exceeded the renderer's axis limit (default `4096`), or exceeded the `16,777,216`-pixel ceiling. | Keep card dimensions positive and within bounds, or adjust `WithMaxDimensions` / `OG_IMAGE_MAX_WIDTH` and `OG_IMAGE_MAX_HEIGHT`. |
| `ogimage.ErrTextTooLong` | A card text field exceeded `MaxTextBytes` (default `65,536` bytes). | Truncate untrusted input before constructing `Card`, or raise the limit with `WithMaxTextBytes`. |
| `ogimage.ErrInvalidFontData` or `ErrFontTooLarge` | Bytes passed to `WithFontData` were empty, unreadable, larger than `16 MiB` per file/collection, or exceeded the `64`-face limit. | Supply a valid TrueType (`.ttf`) or OpenType (`.otf`) font within the size and face limits (WOFF/WOFF2 are not supported). |
| `ogimage.ErrSVGParse` | A custom template or `RasterizeSVG` input had malformed XML, multiple root elements, duplicate attributes, a `DOCTYPE`/`ENTITY` declaration, exceeded `1 MiB` or structural limits, or lacked a root `<svg>` element. | Escape dynamic text with `ogimage.EscapeXML`, omit DTD declarations, and set valid `width`/`height` or `viewBox` on the single root `<svg>`. |
| `ogimage.ErrInvalidCacheControl` | `WithCacheControl` received an empty string, or `WithCacheControl` / `OG_IMAGE_CACHE_CONTROL` contained control characters (other than horizontal tab), CR/LF line breaks, or non-ASCII bytes. (A blank `OG_IMAGE_CACHE_CONTROL` env var is treated as unset and uses the default.) | Supply printable ASCII without CR/LF or control characters, such as `public, max-age=3600`. |
| Embedded `<image href="...">` is missing | Rasterization strips `<image>` tags and external `href` attributes to prevent filesystem or network access. | Draw vector shapes inline in SVG rather than referencing external assets. |
