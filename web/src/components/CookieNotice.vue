<script setup>
import { onBeforeUnmount, onMounted, ref } from 'vue'
import {
  COOKIE_NOTICE_TEXT,
  dismissCookieNotice,
  isCookieNoticeDismissed,
  watchCookieNotice,
} from '../../../shared/cookieNotice.js'
import '../../../shared/cookieNotice.css'

const visible = ref(!isCookieNoticeDismissed())
let stopWatching = () => {}

function dismiss() {
  dismissCookieNotice()
  visible.value = false
}

onMounted(() => {
  stopWatching = watchCookieNotice(() => { visible.value = false })
})
onBeforeUnmount(() => stopWatching())
</script>

<template>
  <aside
    v-if="visible"
    class="llmcake-cookie-notice"
    aria-label="Cookies and site data"
    data-testid="cookie-notice"
  >
    <p>{{ COOKIE_NOTICE_TEXT }}</p>
    <button
      type="button"
      data-testid="cookie-notice-dismiss"
      aria-label="Got it, dismiss cookies and site data notice"
      @click="dismiss"
    >
      Got it
    </button>
  </aside>
</template>
