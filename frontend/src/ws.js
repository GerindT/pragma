import { ref, onMounted, onUnmounted } from 'vue'

const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
const wsUrl = `${protocol}//${window.location.host}/api/ws`
let ws = null
let reconnectTimer = null
const listeners = new Map()

export function useWebSocket() {
  const connected = ref(false)

  function connect() {
    if (ws && ws.readyState === WebSocket.OPEN) return
    ws = new WebSocket(wsUrl)

    ws.onopen = () => {
      connected.value = true
      console.log('[WS] Connected')
    }

    ws.onmessage = (event) => {
      try {
        const msg = JSON.parse(event.data)
        if (listeners.has(msg.type)) {
          listeners.get(msg.type).forEach(fn => fn(msg))
        }
      } catch (e) {
        console.warn('[WS] Bad message:', e)
      }
    }

    ws.onclose = () => {
      connected.value = false
      console.log('[WS] Disconnected, reconnecting in 3s...')
      reconnectTimer = setTimeout(connect, 3000)
    }

    ws.onerror = () => {
      ws?.close()
    }
  }

  function on(type, fn) {
    if (!listeners.has(type)) listeners.set(type, [])
    listeners.get(type).push(fn)
  }

  function off(type, fn) {
    if (!listeners.has(type)) return
    const fns = listeners.get(type).filter(f => f !== fn)
    if (fns.length) listeners.set(type, fns)
    else listeners.delete(type)
  }

  onMounted(() => connect())
  onUnmounted(() => {
    clearTimeout(reconnectTimer)
    ws?.close()
    listeners.clear()
  })

  return { connected, on, off }
}
