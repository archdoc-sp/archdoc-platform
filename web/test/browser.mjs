// What the browser checks share: a tab driven through Chrome's DevTools protocol, each in a browser
// context of its own when asked — another person's browser — and the newest link emailed to an
// address, read from Mailpit.
import { writeFileSync } from 'node:fs'

export function setup(port, base, mailpit, shots) {
  const sleep = (ms) => new Promise((r) => setTimeout(r, ms))
  // One tab, in a browser context of its own: its own cookies, as another person's browser.
  async function tab(isolated) {
    const browser = await (await fetch(`http://127.0.0.1:${port}/json/version`)).json()
    const root = new WebSocket(browser.webSocketDebuggerUrl)
    await new Promise((r) => root.addEventListener('open', r))
    let n = 0
    const rootSend = (method, params = {}) =>
      new Promise((r) => {
        const id = ++n
        const on = (m) => {
          const d = JSON.parse(m.data)
          if (d.id === id) (root.removeEventListener('message', on), r(d.result))
        }
        root.addEventListener('message', on)
        root.send(JSON.stringify({ id, method, params }))
      })
    const ctx = isolated ? (await rootSend('Target.createBrowserContext')).browserContextId : undefined
    const { targetId } = await rootSend('Target.createTarget', { url: 'about:blank', ...(ctx ? { browserContextId: ctx } : {}) })
    await sleep(300)
    const page = (await (await fetch(`http://127.0.0.1:${port}/json/list`)).json()).find((t) => t.id === targetId)
    const ws = new WebSocket(page.webSocketDebuggerUrl)
    await new Promise((r) => ws.addEventListener('open', r))
    let id = 0
    const pending = new Map()
    ws.addEventListener('message', (m) => {
      const d = JSON.parse(m.data)
      if (d.id && pending.has(d.id)) (pending.get(d.id)(d), pending.delete(d.id))
    })
    const send = (method, params = {}) => new Promise((r) => { const i = ++id; pending.set(i, r); ws.send(JSON.stringify({ id: i, method, params })) })
    const js = async (expr) => {
      const r = await send('Runtime.evaluate', { expression: expr, awaitPromise: true, returnByValue: true })
      if (r.result?.exceptionDetails) throw new Error(JSON.stringify(r.result.exceptionDetails))
      return r.result?.result?.value
    }
    await send('Network.enable')
    await send('Page.enable')
    await send('Emulation.setDeviceMetricsOverride', { width: 1280, height: 860, deviceScaleFactor: 1, mobile: false })
    const t = {
      js,
      send,
      async open(path) {
        await send('Page.navigate', { url: base + path })
        await sleep(1800)
      },
      // Waits until expr is truthy, up to six seconds.
      async until(expr) {
        for (let i = 0; i < 40; i++) {
          try {
            const v = await js(expr)
            if (v) return v
          } catch {}
          await sleep(150)
        }
        return js(expr).catch(() => undefined)
      },
      text: (sel) => js(`document.querySelector(${JSON.stringify(sel)})?.textContent ?? null`),
      click: (sel, label) =>
        js(`(() => { const all = [...document.querySelectorAll(${JSON.stringify(sel)})]; const b = ${label ? `all.find(e => e.textContent.includes(${JSON.stringify(label)}))` : 'all[0]'}; if (!b) return false; b.click(); return true })()`),
      // Types into an input the way a person does, so React sees it.
      type: (sel, value) =>
        js(`(() => { const el = [...document.querySelectorAll('.acc-field')].find(f => f.textContent.includes(${JSON.stringify(sel)}))?.querySelector('input'); if (!el) return false;
          const set = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set; set.call(el, ${JSON.stringify(value)}); el.dispatchEvent(new Event('input', { bubbles: true })); return true })()`),
      path: () => js('location.pathname + location.hash'),
      async shot(name) {
        if (!shots) return
        const r = await send('Page.captureScreenshot', { format: 'png' })
        writeFileSync(`${shots}/${name}.png`, Buffer.from(r.result.data, 'base64'))
      },
      close: () => (ws.close(), root.close()),
    }
    return t
  }

  // The newest email to an address, from Mailpit, and the link in it.
  async function linkFor(to, kind) {
    for (let i = 0; i < 30; i++) {
      const list = await (await fetch(`${mailpit}/api/v1/search?query=${encodeURIComponent(`to:"${to}"`)}`)).json()
      for (const m of list.messages ?? []) {
        const full = await (await fetch(`${mailpit}/api/v1/message/${m.ID}`)).json()
        const link = full.Text.match(new RegExp(`${base}/${kind}#[^\\s]+`))
        if (link) return { subject: full.Subject, link: link[0] }
      }
      await sleep(300)
    }
    throw new Error(`no ${kind} email to ${to}`)
  }

  return { tab, linkFor, sleep }
}
