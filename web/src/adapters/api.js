async function readJson(response) {
  try {
    return await response.json()
  } catch {
    return null
  }
}

function isClaim(body) {
  return Boolean(
    body
    && typeof body === 'object'
    && typeof body.cake_name === 'string'
    && body.cake_name !== ''
    && typeof body.id === 'string'
    && body.id !== '',
  )
}

export async function postClaim(feedback) {
  let response
  try {
    response = await globalThis.fetch('/v1/claims', {
      method: 'POST',
      headers: {
        Accept: 'application/json',
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({ feedback }),
    })
  } catch {
    return { awarded: false, status: 0, reason: '', claim: null }
  }
  const body = await readJson(response)
  if (response.status === 201) {
    return {
      awarded: true,
      status: 201,
      reason: '',
      claim: isClaim(body) ? body : null,
    }
  }
  const reason = body && typeof body.reason === 'string' ? body.reason : ''
  return { awarded: false, status: response.status, reason, claim: null }
}

export async function getClaims() {
  const response = await globalThis.fetch('/v1/claims?limit=200&order=desc', {
    headers: { Accept: 'application/json' },
  })
  if (!response.ok) throw new Error('claims failed')
  const body = await readJson(response)
  if (!body || !Array.isArray(body.claims)) throw new Error('claims failed')
  return body
}

export async function getCakes() {
  const response = await globalThis.fetch('/v1/cakes', {
    headers: { Accept: 'application/json' },
  })
  if (!response.ok) throw new Error('cakes failed')
  const body = await readJson(response)
  if (!body || !Array.isArray(body.cakes)) throw new Error('cakes failed')
  return body.cakes
}
