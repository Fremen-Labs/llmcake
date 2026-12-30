import textFloor from '../shared/textFloor.mjs'
import tailwindcss from 'tailwindcss'
import autoprefixer from 'autoprefixer'

export default {
  plugins: [tailwindcss(), autoprefixer(), textFloor()],
}
