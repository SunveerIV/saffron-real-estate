import { useState, type SubmitEvent } from 'react'
import './App.css'

const api = '/api/v1/house-buy-requests'

async function readResponse(response: Response) {
  const data = await response.json()
  if (!response.ok) throw new Error(data.error?.message || 'Request failed.')
}

function NewRequest() {
  const [sending, setSending] = useState(false)
  const [confirmation, setConfirmation] = useState('')

  async function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = event.currentTarget
    const { offer, ...fields } = Object.fromEntries(new FormData(form))
    setSending(true)
    setConfirmation('Sending…')
    try {
      const response = await fetch(api, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          ...fields,
          price_offered_cents: Math.round(Number(offer) * 100),
        }),
      })
      await readResponse(response)
      form.reset()
      setConfirmation('Request sent.')
    } catch (error) {
      setConfirmation(error instanceof Error ? error.message : 'Could not send request.')
    } finally {
      setSending(false)
    }
  }

  return (
    <section>
      <h2>New request</h2>
      <form id="create" onSubmit={submit}>
        <div className="pair">
          <label>First name<input name="first_name" autoComplete="given-name" required pattern=".*\S.*" /></label>
          <label>Last name<input name="last_name" autoComplete="family-name" required pattern=".*\S.*" /></label>
        </div>
        <label>Email<input type="email" name="email" autoComplete="email" required /></label>
        <label>Property address<input name="address" placeholder="Street, city, state, ZIP" required pattern=".*\S.*" /></label>
        <label>Offer (USD)<input name="offer" type="number" min="0" max="9999999999999" step="0.01" placeholder="350000.00" required /></label>
        <label>Comments (optional)<textarea name="comments" maxLength={200} rows={3} /></label>
        <button disabled={sending}>Send request</button>
      </form>
      <p role="status">{confirmation}</p>
    </section>
  )
}

export default function App() {
  const [sending, setSending] = useState(false)
  const [status, setStatus] = useState('Enter your buyer email to receive a sign-in link.')

  async function sendMagicLink(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    const email = new FormData(event.currentTarget).get('email')
    setSending(true)
    setStatus('Sending email…')
    try {
      const response = await fetch('/api/v1/auth/magic-link', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email }),
      })
      await readResponse(response)
      setStatus('Check your inbox for a sign-in link.')
    } catch (error) {
      setStatus(error instanceof Error ? error.message : 'Could not send email.')
    } finally {
      setSending(false)
    }
  }

  return (
    <>
      <header>
        <svg width="32" height="32" viewBox="0 0 32 32" aria-hidden="true">
          <circle cx="22" cy="10" r="9" fill="#ffbd50" />
          <path d="M2 17 14 6l12 11v12h-8V19h-8v10H2Z" fill="#184b40" />
        </svg>
        Saffron Real Estate
      </header>
      <h1>Send a Buy Request</h1>
      <main>
        <NewRequest />
        <section>
          <h2>View requests</h2>
          <form id="lookup" onSubmit={sendMagicLink}>
            <label>
              Buyer email
              <input name="email" type="email" autoComplete="email" required readOnly={sending} onChange={() => setStatus('')} />
            </label>
            <button disabled={sending}>Find requests</button>
          </form>
          <p role="status">{status}</p>
        </section>
      </main>
    </>
  )
}
