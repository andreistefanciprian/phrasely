const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const {audioURL, createController} = require('./static/landing-audio.js');

function element() {
  return {
    dataset: {}, attributes: {}, events: {}, textContent: '', currentTime: 0, src: '', currentSrc: '',
    label: {textContent: ''},
    addEventListener(name, fn) { this.events[name] = fn; },
    setAttribute(name, value) { this.attributes[name] = value; },
    removeAttribute(name) { delete this.attributes[name]; if (name === 'src') this.src = ''; },
    querySelector() { return this.label; },
    pause() { this.paused = true; },
    play() { this.paused = false; return Promise.resolve(); }
  };
}

test('manifest audio paths combine with the configured origin', () => {
  assert.equal(audioURL('https://assets.livingvocabulary.com/', '/landing/hash.mp3'), 'https://assets.livingvocabulary.com/landing/hash.mp3');
  assert.equal(audioURL('https://assets.livingvocabulary.com', 'https://evil.example/file.mp3'), '');
  assert.equal(audioURL('https://assets.livingvocabulary.com', '//evil.example/file.mp3'), '');
  assert.equal(audioURL('https://assets.livingvocabulary.com', ''), '');
});

test('controller uses STOP while loading and playing, then resets', async () => {
  const audio = element(), button = element(), error = element();
  let resolvePlay;
  audio.play = () => new Promise(resolve => { resolvePlay = resolve; });
  const controller = createController({audio, button, error, currentURL: () => 'https://assets.example/landing/hash.mp3'});
  const pending = controller.toggle();
  assert.equal(controller.getState(), 'loading');
  assert.equal(button.label.textContent, 'STOP');
  assert.equal(button.attributes['aria-busy'], 'true');
  resolvePlay();
  await pending;
  assert.equal(controller.getState(), 'playing');
  controller.stop();
  assert.equal(controller.getState(), 'stopped');
  assert.equal(button.label.textContent, 'LISTEN');
  assert.equal(audio.src, '');
  assert.equal(audio.currentTime, 0);
});

test('controller recovers from unavailable audio and permits retry', async () => {
  const audio = element(), button = element(), error = element();
  audio.play = () => Promise.reject(new Error('unavailable'));
  const controller = createController({audio, button, error, currentURL: () => 'https://assets.example/landing/missing.mp3'});
  await controller.toggle();
  assert.equal(controller.getState(), 'stopped');
  assert.equal(error.textContent, "Couldn't play this phrase. Try again.");
  assert.equal(button.attributes['aria-pressed'], 'false');
});

test('stale media events cannot interrupt a newer phrase', async () => {
  const audio = element(), button = element(), error = element();
  let currentURL = 'https://assets.example/landing/first.mp3';
  const controller = createController({audio, button, error, currentURL: () => currentURL});

  await controller.toggle();
  audio.currentSrc = currentURL;
  controller.stop();
  currentURL = 'https://assets.example/landing/second.mp3';
  await controller.toggle();
  assert.equal(controller.getState(), 'playing');

  audio.currentSrc = 'https://assets.example/landing/first.mp3';
  audio.events.ended();
  audio.events.error();
  assert.equal(controller.getState(), 'playing');
  assert.equal(error.textContent, '');

  audio.currentSrc = currentURL;
  audio.events.ended();
  assert.equal(controller.getState(), 'stopped');
});

test('button activation does not bubble into phrase shuffle', async () => {
  const audio = element(), button = element(), error = element();
  createController({audio, button, error, currentURL: () => 'https://assets.example/landing/hash.mp3'});
  let stopped = false;
  await button.events.click({stopPropagation() { stopped = true; }});
  assert.equal(stopped, true);
});

test('landing Listen control stays transparent across browser interaction states', () => {
  const css = fs.readFileSync('./static/app.css', 'utf8');
  assert.match(css, /\.landing-listen \{[^}]*-webkit-appearance: none;[^}]*appearance: none;[^}]*background: transparent;[^}]*box-shadow: none;/);
  assert.match(css, /\.landing-listen:hover, \.landing-listen:focus-visible \{[^}]*background: transparent;/);
});
