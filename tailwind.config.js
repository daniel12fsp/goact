/** @type {import('tailwindcss').Config} */
export default {
  content: [
    "./index.html",
    "./src/**/*.{js,ts,jsx,tsx}",
  ],
  theme: {
    extend: {
      colors: {
        bar: {
          bg: '#1e1e2e',
          fg: '#cdd6f4',
          accent: '#89b4fa',
          warning: '#f9e2af',
          error: '#f38ba8',
          muted: '#6c7086',
        },
      },
      fontFamily: {
        sans: ['system-ui', '-apple-system', 'BlinkMacSystemFont', 'Segoe UI', 'Roboto', 'sans-serif'],
        mono: ['ui-monospace', 'SFMono-Regular', 'Menlo', 'Monaco', 'Consolas', 'monospace'],
      },
      fontSize: {
        'bar': ['14px', { lineHeight: '1' }],
      },
      spacing: {
        'bar': '28px',
      },
    },
  },
  plugins: [],
}
