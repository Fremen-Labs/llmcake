import type { Config } from "tailwindcss";

export default {
  content: ["./index.html", "./src/**/*.{ts,tsx}"],
  theme: {
    container: {
      center: true,
      padding: {
        DEFAULT: "1.25rem",
        sm: "1.5rem",
        lg: "2.5rem",
        xl: "3.5rem",
      },
      screens: {
        "2xl": "1280px",
      },
    },
    extend: {
      fontFamily: {
        display: [
          "ui-rounded",
          '"SF Pro Rounded"',
          '"Hiragino Maru Gothic ProN"',
          "Quicksand",
          '"Trebuchet MS"',
          "system-ui",
          "sans-serif",
        ],
        sans: [
          '"SF Pro Text"',
          "system-ui",
          "-apple-system",
          '"Segoe UI"',
          "Roboto",
          "sans-serif",
        ],
        mono: [
          "ui-monospace",
          '"SF Mono"',
          "Menlo",
          "Monaco",
          "Consolas",
          "monospace",
        ],
      },
      colors: {
        cream: "#FFF7EA",
        tile: "#F3E6D3",
        frosting: "#FF4D8D",
        arcade: "#2EC4FF",
        candle: "#FFC82C",
        cocoa: "#2A1B2E",
        mint: "#7ADFFF",
        berry: "#FF4D8D",
        crust: "#FFC82C",
      },
      boxShadow: {
        toy: "4px 4px 0px #2A1B2E",
        "toy-sm": "3px 3px 0px #2A1B2E",
        "toy-press": "1px 1px 0px #2A1B2E",
        "toy-lift": "6px 6px 0px #2A1B2E",
      },
      borderWidth: {
        3: "2.5px",
      },
      borderRadius: {
        voxel: "14px",
      },
    },
  },
  plugins: [],
} satisfies Config;
