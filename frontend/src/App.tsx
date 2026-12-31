import { useRef, useState, type SubmitEvent } from 'react'
import './App.css'

const api = '/api/v1/house-buy-requests'
const currency = new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD' })

interface BuyRequest {
  id: string
  address: string
  first_name: string
  last_name: string
  time_received: string
  price_offered_cents: number
  comments: string
}

async function readResponse(response: Response) {
  const data = await response.json()
  if (!response.ok) throw new Error(data.error?.message || 'Request failed.')
  return data
}

function NewRequest({ onCreated }: { onCreated: (email: string) => void }) {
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
      onCreated(String(fields.email))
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
  const [email, setEmail] = useState('')
  const [requests, setRequests] = useState<BuyRequest[]>([])
  const [status, setStatus] = useState('Enter the email used to submit your requests.')
  const searchId = useRef(0)

  async function lookup(buyer: string) {
    const id = ++searchId.current
    setEmail(buyer)
    setRequests([])
    setStatus('Loading requests…')
    try {
      const response = await fetch(api + '?' + new URLSearchParams({ email: buyer }))
      const items: BuyRequest[] = response.status === 404 ? [] : await readResponse(response)
      if (id !== searchId.current) return
      setRequests(items)
      setStatus(items.length ? '' : 'No requests found for this email.')
    } catch (error) {
      if (id !== searchId.current) return
      setStatus(error instanceof Error ? error.message : 'Could not load requests.')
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
        <NewRequest onCreated={lookup} />
        <section>
          <h2>View requests</h2>
          <form id="lookup" onSubmit={event => {
            event.preventDefault()
            lookup(email)
          }}>
            <label>
              Buyer email
              <input name="email" type="email" required value={email} onChange={event => {
                searchId.current++
                setEmail(event.target.value)
                setRequests([])
                setStatus('')
              }} />
            </label>
            <button>Find requests</button>
          </form>
          <p role="status">{status}</p>
          {requests.map(item => (
            <article key={item.id}>
              <strong>{item.address}</strong>
              <p>{currency.format(item.price_offered_cents / 100)}</p>
              <p>{item.first_name} {item.last_name} · {new Date(item.time_received).toLocaleString()}</p>
              <p>{item.comments}</p>
            </article>
          ))}
        </section>
      </main>
    </>
  )
}
