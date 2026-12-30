// Build-time text floor: keeps each element's own size unless it is below the
// current minimum (--text-floor), so headings retain their original hierarchy.
export default function textFloor() {
  const skip = /^(inherit|initial|unset|revert|revert-layer|0|0px|0rem|0em|xx-small|x-small|small|medium|large|x-large|xx-large|xxx-large|smaller|larger)$/i
  return {
    postcssPlugin: 'llmcake-text-floor',
    Declaration: {
      'font-size'(decl) {
        const value = decl.value.trim()
        if (skip.test(value) || value.includes('--text-floor') || value.includes('--fluid-root')) return
        const selector = decl.parent && decl.parent.selector ? decl.parent.selector : ''
        if (/^(html|:root)$/.test(selector.trim())) return
        decl.value = 'max(var(--text-floor, 0px), ' + value + ')'
      },
    },
  }
}
