const colors = require('tailwindcss/colors')

/** @type {import('tailwindcss').Config} */
module.exports = {
  content: ['./index.html', './src/**/*.{vue,js}'],
  darkMode: 'class',
  theme: {
    extend: {
      colors: {
        primary: '#7c83ff',
        // Keep the shades: a plain string would remove classes like text-green-300.
        green: { ...colors.green, DEFAULT: '#31d0aa' },
        orange: { ...colors.orange, DEFAULT: '#ff8a65' },
        background: '#0a0b18',
        panel: '#14162b'
      },
      boxShadow: {
        custom: '0 20px 40px rgba(0,0,0,0.28)'
      }
    }
  }
}
