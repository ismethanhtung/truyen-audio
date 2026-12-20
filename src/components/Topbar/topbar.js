import {getSession,sessionToken} from '/shared/api.js'
export {getSession,sessionToken}
const header = document.getElementById('siteHeader')
if (header && header.dataset.page !== 'auth') {
  const guest = header.querySelector('.tt-guest-links')
  const avatar = header.querySelector('.tt-avatar')
  async function showAccount(refresh = false) {
    // Keep the auth slot in the layout, but never paint guest actions for an unchecked session.
    guest.hidden = Boolean(sessionToken())
    avatar.hidden = true
    if (!guest.hidden) return
    try {
      const me = await getSession({refresh})
      guest.hidden = Boolean(me.email)
      avatar.hidden = !me.email
    } catch {
      // A transient failure isn't proof of logout; let the account link offer a retry.
      avatar.hidden = false
    }
  }
  showAccount()
  addEventListener('pageshow', event => { if (event.persisted) showAccount(true) })
}
