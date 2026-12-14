// Where a search looks: the server's place list. "INDIA" is anywhere in India, "CITY:<key>" one Indian city,
// "REMOTE_INDIA" remote jobs open to people in India, "COUNTRY:<code>" a country abroad. Empty means anywhere.

export const INDIA = 'INDIA'
export const REMOTE_INDIA = 'REMOTE_INDIA'
const CITY = 'CITY:'
const COUNTRY = 'COUNTRY:'

export const cityKeys = (places: string[]) => places.filter((p) => p.startsWith(CITY)).map((p) => p.slice(CITY.length))
export const countryCodes = (places: string[]) =>
  places.filter((p) => p.startsWith(COUNTRY)).map((p) => p.slice(COUNTRY.length))

const without = (places: string[], drop: (p: string) => boolean) => places.filter((p) => !drop(p))

/** Anywhere in India already covers every city, so turning it on clears the city list. */
export const withIndia = (places: string[], on: boolean) =>
  on ? [INDIA, ...without(places, (p) => p === INDIA || p.startsWith(CITY))] : without(places, (p) => p === INDIA)

/** Picking cities narrows India down to them, so it turns "Anywhere in India" off. */
export const withCities = (places: string[], keys: string[]) => [
  ...without(places, (p) => p.startsWith(CITY) || (keys.length > 0 && p === INDIA)),
  ...keys.map((k) => CITY + k),
]

export const withRemote = (places: string[], on: boolean) =>
  on ? [...without(places, (p) => p === REMOTE_INDIA), REMOTE_INDIA] : without(places, (p) => p === REMOTE_INDIA)

export const withCountries = (places: string[], codes: string[]) => [
  ...without(places, (p) => p.startsWith(COUNTRY)),
  ...codes.map((c) => COUNTRY + c),
]
