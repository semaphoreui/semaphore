// Colours of the interface, in two layers: the palette (what the colour is) and the themes (what
// it is for). Components name a theme colour: `color="pro"` on a Vuetify component,
// `rgb(var(--v-theme-pro))` in styles. The palette is not used outside this file.
const palette = {
  white: '#FFFFFF',
  grey50: '#F8F8F8',
  grey800: '#424242',
  grey900: '#262626',
  grey950: '#1E1E1E',
  teal700: '#005057',
  teal900: '#003236',
  blue100: '#82B1FF',
  blue500: '#2196F3',
  blue700: '#1976D2',
  lightBlue800: '#0277BD',
  green500: '#4CAF50',
  green800: '#2E7D32',
  red400: '#FF5252',
  red700: '#D32F2F',
  orange600: '#FB8C00',
  orange800: '#B45309',
  amber800: '#FF8F00',
  pink400: '#F14668',
  pink600: '#D6294F',
  pinkA200: '#FF4081',
};

// In the light theme `primary`, `error`, `info`, `success`, `warning` and `pro` are read as text on
// white with a contrast of 4.5 (WCAG AA; tests/unit/design-system-colors.spec.js).
const themeColors = {
  light: {
    primary: palette.blue700,
    secondary: palette.grey800,
    accent: palette.blue100,
    error: palette.red700,
    info: palette.lightBlue800,
    success: palette.green800,
    warning: palette.orange800,
    // The side menu.
    brand: palette.teal700,
    // Every Pro and Enterprise marker.
    pro: palette.pink600,
    // A panel that stands out from the page (HighlightedCard).
    'surface-raised': palette.grey50,
    // `amber darken-3` of the palette with white text: Vuetify 2 drew coloured buttons and alerts
    // dark (white text), Vuetify 4 picks black for this colour.
    'amber-darken-3': palette.amber800,
    'on-amber-darken-3': palette.white,
  },
  dark: {
    background: palette.grey950,
    primary: palette.blue500,
    secondary: palette.grey800,
    accent: palette.pinkA200,
    error: palette.red400,
    info: palette.blue500,
    success: palette.green500,
    warning: palette.orange600,
    brand: palette.teal900,
    pro: palette.pink400,
    'surface-raised': palette.grey900,
    'amber-darken-3': palette.amber800,
    'on-amber-darken-3': palette.white,
  },
};

export default themeColors;
