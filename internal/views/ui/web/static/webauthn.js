// Passkey ceremonies for OpenFief's built-in UI (D-26, D-60). The UI's server
// relays each step to the core's AuthService; options and credentials travel
// in the WebAuthn Level 3 JSON forms, so this file only parses and serializes
// them with the browser's own helpers. No library, nothing inline (CSP).
'use strict';

(function () {
  // The enrollment code arrives in the link's fragment (#code=...), which the
  // browser never sends to a server. Read it once and drop it from the URL
  // and the history, so it doesn't linger in the address bar.
  const params = new URLSearchParams(window.location.hash.slice(1));
  const enrollmentCode = params.get('code') || '';
  if (enrollmentCode) {
    history.replaceState(null, '', window.location.pathname);
  }

  // The page that lists the invitations left is the answer to the sign-out form.
  // Under the login page's address, Back and Reload ask for that page instead of
  // sending the form, and signing out everywhere, again.
  const answered = document.querySelector('[data-address]');
  if (answered) {
    history.replaceState(null, '', answered.dataset.address);
  }

  function supported() {
    return typeof window.PublicKeyCredential === 'function' &&
      typeof PublicKeyCredential.parseRequestOptionsFromJSON === 'function' &&
      typeof PublicKeyCredential.parseCreationOptionsFromJSON === 'function';
  }

  async function postJSON(url, body) {
    const response = await fetch(url, {
      method: 'POST',
      credentials: 'same-origin',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    });
    if (response.redirected) {
      // The session ended: the server sent us to sign in.
      window.location.assign(response.url);
      throw Object.assign(new Error('Your session ended. Sign in again.'), { answered: true });
    }
    let data = {};
    try {
      data = await response.json();
    } catch (_) {
      data = {};
    }
    if (!response.ok) {
      throw Object.assign(new Error(data.error || 'The request failed (' + response.status + ').'), { answered: Boolean(data.error) });
    }
    return data;
  }

  // assertion asks for a passkey the options name, and returns its answer.
  async function assertion(options) {
    const publicKey = PublicKeyCredential.parseRequestOptionsFromJSON(JSON.parse(options));
    const credential = await navigator.credentials.get({ publicKey });
    return JSON.stringify(credential.toJSON());
  }

  // creation has the device create a passkey as the options say.
  async function creation(options) {
    const publicKey = PublicKeyCredential.parseCreationOptionsFromJSON(JSON.parse(options));
    const credential = await navigator.credentials.create({ publicKey });
    return JSON.stringify(credential.toJSON());
  }

  function passkeyName() {
    const input = document.getElementById('passkey-name');
    return input ? input.value : '';
  }

  // check confirms with a passkey in the signed-in session (D-183): an
  // assertion like a login's, after which removing a passkey and creating a
  // script token are allowed for five minutes.
  async function check() {
    const begin = await postJSON('/passkey-check/begin', {});
    await postJSON('/passkey-check/finish', { ceremonyId: begin.ceremonyId, credential: await assertion(begin.options) });
  }

  // login signs in and opens the page that was asked for, which the server checked
  // when it wrote it into the button, or else the overview.
  async function login(button) {
    const begin = await postJSON('/login/passkey/begin', {});
    const done = await postJSON('/login/passkey/finish', {
      ceremonyId: begin.ceremonyId,
      credential: await assertion(begin.options),
    });
    window.location.assign(button.dataset.next || done.redirect);
  }

  // register creates a passkey with the enrollment link's code.
  async function register() {
    const begin = await postJSON('/enroll/begin', { code: enrollmentCode });
    const done = await postJSON('/enroll/finish', {
      ceremonyId: begin.ceremonyId,
      credential: await creation(begin.options),
      name: passkeyName(),
    });
    window.location.assign(done.redirect);
  }

  // Adding a passkey in a session takes two prompts, each behind a button of
  // its own (D-183): enroll creates the new passkey, which the core keeps
  // aside, and confirmEnrollment has a passkey the owner already has sign
  // exactly it. pending is the signature the core waits for between them.
  let pending = null;

  function showStep(step) {
    document.querySelectorAll('[data-enroll-step]').forEach(function (el) {
      el.hidden = el.dataset.enrollStep !== step;
    });
  }

  async function enroll() {
    const begin = await postJSON('/settings/passkeys/begin', {});
    pending = await postJSON('/settings/passkeys/sign', {
      ceremonyId: begin.ceremonyId,
      credential: await creation(begin.options),
      name: passkeyName(),
    });
    document.querySelector('[data-enroll-name]').textContent = pending.name;
    document.querySelector('[data-enroll-host]').textContent = pending.host;
    showStep('confirm');
    document.querySelector('[data-enroll-step="confirm"]').focus();
  }

  async function confirmEnrollment() {
    const credential = await assertion(pending.options);
    // The core takes one answer: whatever it says, there is nothing left to
    // confirm, and adding a passkey starts again.
    const ceremonyId = pending.ceremonyId;
    pending = null;
    showStep('create');
    const done = await postJSON('/settings/passkeys/finish', { ceremonyId: ceremonyId, credential: credential });
    window.location.assign(done.redirect);
  }

  // sign has a passkey sign what the form describes, whose options the core
  // made from it (D-183), and posts the form with the signature.
  async function sign(button) {
    const form = document.getElementById(button.dataset.form);
    form.elements.credential.value = await assertion(form.dataset.options);
    form.submit();
  }

  // approve has a passkey sign the request the page shows (D-244). It sends the
  // digest the page was served with, so the core refuses to begin when something
  // else waits by now. When no answer comes to the signature, or one that
  // says nothing, it may count all the
  // same: the request's page opens again and says so.
  async function approve(button) {
    const begin = await postJSON(button.dataset.action + '/sign/begin', { shown: button.dataset.shown });
    const credential = await assertion(begin.options);
    let done;
    try {
      done = await postJSON(button.dataset.action + '/sign/finish', { ceremonyId: begin.ceremonyId, credential: credential });
    } catch (err) {
      if (err.answered) {
        throw err;
      }
      done = {};
    }
    if (!done || typeof done.redirect !== 'string' || !done.redirect) {
      done = { redirect: button.dataset.action + '?unsure' };
    }
    window.location.assign(done.redirect);
  }

  // kill has a passkey sign the kill the page shows, which the core then does at
  // once (D-275). When no answer comes to the signature, or one that says
  // nothing, the kill may have run all the same: the page opens again and says so.
  function kill(button) {
    return signed(button, '/fiefs/kill', { scope: button.dataset.scope, id: button.dataset.id });
  }

  // revoke has a passkey sign that the fief ends, which the core then does at once
  // (D-239). When no answer comes, the fief's page opens and says so.
  function revoke(button) {
    return signed(button, button.dataset.action, {});
  }

  // signed has a passkey sign what the page under path shows, scope naming it, and
  // opens where the answer leads, or the button's own address when there is none.
  async function signed(button, path, scope) {
    const begin = await postJSON(path + '/sign/begin', scope);
    const credential = await assertion(begin.options);
    let done;
    try {
      done = await postJSON(path + '/sign/finish', { ...scope, ceremonyId: begin.ceremonyId, credential: credential });
    } catch (err) {
      if (err.answered) {
        throw err;
      }
      done = {};
    }
    if (!done || typeof done.redirect !== 'string' || !done.redirect) {
      done = { redirect: button.dataset.unsure };
    }
    window.location.assign(done.redirect);
  }

  // shownSale is the sale as the page shows it: each holding's units, and the price
  // the owner typed for one without a latest price.
  function shownSale(below) {
    const holdings = Array.from(document.querySelectorAll('[data-sale-holding]'), function (row) {
      const typed = row.querySelector('[data-sale-price]');
      return {
        fief: row.dataset.fief, isin: row.dataset.isin, symbol: row.dataset.symbol, units: row.dataset.units,
        currency: row.dataset.currency, quoted: 'quoted' in row.dataset, price: typed ? typed.value : '',
      };
    });
    return { below: below, holdings: holdings };
  }

  // sell has a passkey sign the percentage and the units the page shows, which the
  // core then sells (D-271). A percentage typed since the prices were worked out
  // has none on the page, so it is refused. No answer means what it does for a kill.
  async function sell(button) {
    const typed = document.getElementById('sale-below');
    if (typed && typed.value.trim().replace(',', '.') !== button.dataset.below) {
      throw new Error('You changed the percentage. Show the prices for it first.');
    }
    const begin = await postJSON('/fiefs/sell/sign/begin', shownSale(button.dataset.below));
    const credential = await assertion(begin.options);
    let done;
    try {
      done = await postJSON('/fiefs/sell/sign/finish', { ceremonyId: begin.ceremonyId, credential: credential });
    } catch (err) {
      if (err.answered) {
        throw err;
      }
      done = {};
    }
    if (!done || typeof done.redirect !== 'string' || !done.redirect) {
      done = { redirect: button.dataset.unsure };
    }
    window.location.assign(done.redirect);
  }

  // retry confirms with a passkey, then posts the action the core refused
  // for want of a passkey check again, as it was.
  async function retry(button) {
    await check();
    document.getElementById(button.dataset.retry).submit();
  }

  function run(button) {
    switch (button.dataset.webauthn) {
      case 'login':
        return login(button);
      case 'check':
        return retry(button);
      case 'enroll':
        return enroll();
      case 'enroll-confirm':
        return confirmEnrollment();
      case 'approve':
        return approve(button);
      case 'kill':
        return kill(button);
      case 'revoke':
        return revoke(button);
      case 'sell':
        return sell(button);
      case 'sign':
        return sign(button);
      default:
        return register();
    }
  }

  function showError(button, message) {
    const scope = button.closest('section, form') || button.parentElement;
    const box = scope.querySelector('[data-webauthn-error]');
    if (box) {
      box.textContent = message;
      box.hidden = false;
    }
  }

  document.addEventListener('DOMContentLoaded', function () {
    document.querySelectorAll('[data-webauthn]').forEach(function (button) {
      button.addEventListener('click', async function () {
        if (!supported()) {
          showError(button, 'This browser lacks the WebAuthn JSON helpers passkeys need here. Use a current browser.');
          return;
        }
        button.disabled = true;
        try {
          await run(button);
        } catch (err) {
          const cancelled = err && err.name === 'NotAllowedError';
          showError(button, cancelled ? 'The passkey prompt was cancelled or timed out.' : err.message);
        } finally {
          button.disabled = false;
        }
      });
    });
  });
})();
