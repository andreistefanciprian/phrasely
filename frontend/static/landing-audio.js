(function (root) {
  'use strict';

  function audioURL(baseURL, audioPath) {
    if (!audioPath || audioPath[0] !== '/' || audioPath.slice(0, 2) === '//') return '';
    return String(baseURL || '').replace(/\/+$/, '') + audioPath;
  }

  function createController(options) {
    const audio = options.audio;
    const button = options.button;
    const error = options.error;
    let state = 'stopped';
    let request = 0;

    function setState(next) {
      state = next;
      button.dataset.state = next;
      button.querySelector('.landing-listen-label').textContent = next === 'stopped' ? 'LISTEN' : 'STOP';
      button.setAttribute('aria-label', next === 'stopped' ? 'Listen to phrase' : 'Stop phrase audio');
      button.setAttribute('aria-pressed', next === 'stopped' ? 'false' : 'true');
      if (next === 'loading') button.setAttribute('aria-busy', 'true');
      else button.removeAttribute('aria-busy');
    }

    function stop() {
      request++;
      audio.pause();
      audio.currentTime = 0;
      audio.removeAttribute('src');
      setState('stopped');
    }

    function fail() {
      stop();
      error.textContent = "Couldn't play this phrase. Try again.";
    }

    async function toggle() {
      error.textContent = '';
      if (state !== 'stopped') {
        stop();
        return;
      }
      const src = options.currentURL();
      if (!src) {
        fail();
        return;
      }
      const currentRequest = ++request;
      setState('loading');
      audio.src = src;
      try {
        await audio.play();
        if (currentRequest === request) setState('playing');
      } catch (_) {
        if (currentRequest === request) fail();
      }
    }

    button.addEventListener('click', function (event) {
      event.stopPropagation();
      toggle();
    });
    audio.addEventListener('playing', function () { if (state === 'loading') setState('playing'); });
    audio.addEventListener('ended', function () { if (state !== 'stopped') stop(); });
    audio.addEventListener('error', function () { if (state !== 'stopped') fail(); });
    setState('stopped');

    return { stop: stop, toggle: toggle, getState: function () { return state; } };
  }

  const api = { audioURL: audioURL, createController: createController };
  root.PhraselyLandingAudio = api;
  if (typeof module !== 'undefined' && module.exports) module.exports = api;
})(typeof window !== 'undefined' ? window : globalThis);
