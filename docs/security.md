# Security

Understand what `laravel-go-og-image` enforces on untrusted text, custom SVG markup, fonts, and HTTP headers, and what your application remains responsible for.

Report security vulnerabilities privately following the repository's [Security policy](../SECURITY.md).

## What the package enforces

- **XML escaping and control-character stripping:** `DefaultTemplate` passes every text field (`Title`, `Eyebrow`, `Subtitle`, `Footer`) through `ogimage.EscapeXML`, which escapes `&`, `<`, `>`, `"`, and `'` and discards characters forbidden by XML 1.0 (such as NUL and other C0 control characters). Custom templates must also escape user input with `ogimage.EscapeXML`.
- **Hex color validation:** Every `Theme` setter accepts only `#RGB` or `#RRGGBB` ASCII hex strings and rejects any other input with `ErrInvalidColor`, preventing attribute breakout in SVG stop and fill attributes.
- **No remote or local asset fetches:** `RasterizeSVG` strips `<image>` elements and non-fragment `href`/`xlink:href` attributes before rasterization. It never reads local files, makes HTTP requests, or decodes `data:` image URIs.
- **Strict XML and resource bounds:**
  - Dimensions must be positive and within configured axis limits (default `4096 × 4096`) and the hard `MaxPixels` ceiling (`16,777,216` pixels).
  - Card text fields are bounded by `MaxTextBytes` (default `65,536` UTF-8 bytes, configurable via `WithMaxTextBytes`).
  - Fonts passed to `WithFontData` or loaded via `WithSystemFonts` are capped at `MaxFontBytes` (`16 MiB` per input font file or collection) and `MaxFonts` (`64` faces per renderer).
  - `RasterizeSVG` caps SVG input at `MaxSVGBytes` (`1 MiB`), rejects `DOCTYPE` and `ENTITY` declarations, enforces a single `<svg>` root without duplicate attributes or trailing non-whitespace text, caps XML nesting depth at `64`, caps element count at `4,096`, and caps rendered text runes at `8,192`.
- **HTTP response hardening:** `WithCacheControl` rejects control characters, CR/LF line breaks, and non-ASCII bytes with `ErrInvalidCacheControl`. Successful Laravel responses always set `X-Content-Type-Options: nosniff`. `CardPNGResponse` returns a generic `500` message on render failure without exposing internal error text.

## What your application must still do

- **Pass only developer-authored (trusted) SVG templates to `RasterizeSVG` and `RenderWithTemplate`:** Arbitrary untrusted SVG uploads from end users are out of scope; the SVG size, depth, and element bounds are defense-in-depth limits, not a sandbox for hostile SVG documents. User-supplied text belongs in `Card` fields escaped with `ogimage.EscapeXML`.
- **Rate-limit and cache dynamic OG routes:** PNG rasterization is CPU-bound. Put a CDN, reverse proxy, or application cache in front of routes that derive card titles from request parameters, and validate or sign dynamic route parameters so attackers cannot force unbounded unique renders.
- **Serve SVG carefully:** If you serve `image/svg+xml` directly via `SVGResponse` with custom templates, ensure your custom template escapes all interpolated values with `ogimage.EscapeXML` and does not embed `<script>` or event-handler attributes.
