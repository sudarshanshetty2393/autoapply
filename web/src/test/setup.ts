import '@testing-library/jest-dom/vitest'

// jsdom has no ResizeObserver; Radix (checkbox, slider) measures with it
globalThis.ResizeObserver ??= class {
  observe() {}
  unobserve() {}
  disconnect() {}
}
