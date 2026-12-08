// Self-hosted brand fonts (Fontsource, OFL). Each CSS file declares
// unicode-range subsets, so an English page never downloads Arabic glyphs
// and vice versa. No request goes to Google at build or run time.
import "@fontsource-variable/bricolage-grotesque"; // Latin UI + display, 500–800
import "@fontsource-variable/cairo"; // Arabic UI + body, 500–700
import "@fontsource/lalezar/400.css"; // Arabic display (28px and up only)
import "@fontsource-variable/caveat"; // Latin handwritten annotations
import "@fontsource/aref-ruqaa/700.css"; // Arabic handwritten annotations
import "@fontsource-variable/jetbrains-mono"; // code, tokens (always LTR)
