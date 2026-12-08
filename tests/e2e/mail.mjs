import { readFileSync } from 'node:fs'
import { createServer } from 'node:http'
import { createServer as createSecureServer } from 'node:https'

const inbox = new Map()
const alerts = new Map()

createSecureServer({
  cert: readFileSync('/tls/fullchain.pem'),
  key: readFileSync('/tls/privkey.pem'),
}, async (request, response) => {
  if (request.method !== 'POST' || request.url !== '/v3/smtp/email'
    || request.headers['api-key'] !== 'judge-fixture') {
    response.writeHead(404).end()
    return
  }
  try {
    const chunks = []
    for await (const chunk of request) chunks.push(chunk)
    const mail = JSON.parse(Buffer.concat(chunks))
    const code = mail.htmlContent.match(/aria-label="([0-9]{6})"/)?.[1]
    if (!code || !mail.to[0].email.endsWith('@example.test')) throw new Error('Invalid fixture')
    inbox.set(mail.to[0].email, code)
    response.writeHead(201).end('{}')
  } catch {
    response.writeHead(400).end()
  }
}).listen(443)

createServer(async (request, response) => {
  const url = new URL(request.url, 'http://localhost')
  if (url.pathname === '/alerts') {
    if (request.method === 'POST') {
      try {
        const chunks = []
        for await (const chunk of request) chunks.push(chunk)
        const delivery = JSON.parse(Buffer.concat(chunks))
        for (const alert of delivery.alerts) alerts.set(alert.labels.alertname, alert.status)
        response.writeHead(204).end()
      } catch {
        response.writeHead(400).end()
      }
      return
    }
    response.writeHead(200, { 'Content-Type': 'application/json' }).end(JSON.stringify(Object.fromEntries(alerts)))
    return
  }
  const code = inbox.get(url.searchParams.get('email'))
  response.writeHead(code ? 200 : 404).end(code)
}).listen(8080)
