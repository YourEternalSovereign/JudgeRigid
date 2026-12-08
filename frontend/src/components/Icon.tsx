const paths = {
  cube: 'M12 2 22 7.5v9L12 22 2 16.5v-9L12 2Zm0 11L2 7.5m10 5.5 10-5.5M12 13v9M2 12l10 5.5L22 12',
  layers: 'm12 3 9 4.5L12 12 3 7.5 12 3ZM3 12l9 4.5 9-4.5M3 16.5l9 4.5 9-4.5',
  search: 'M20.5 20.5 16 16m2-5a7 7 0 1 1-14 0 7 7 0 0 1 14 0Z',
  sun: 'M12 2v2m0 16v2M2 12h2m16 0h2M4.9 4.9l1.4 1.4m11.4 11.4 1.4 1.4m0-14.2-1.4 1.4M6.3 17.7l-1.4 1.4M17 12a5 5 0 1 1-10 0 5 5 0 0 1 10 0Z',
  moon: 'M20.9 14.4A9.2 9.2 0 0 1 9.6 3.1 9.25 9.25 0 1 0 20.9 14.4Z',
  image: 'M3 5h18v14H3zM3 16l5-5 5 5 3-3 5 5M16 9h.01',
  edit: 'm14 5 5 5M4 20l1-5L16 4a2 2 0 0 1 3 0l1 1a2 2 0 0 1 0 3L9 19z',
  eye: 'M2 12s3.65-6 10-6 10 6 10 6-3.65 6-10 6S2 12 2 12Zm13 0a3 3 0 1 1-6 0 3 3 0 0 1 6 0Z',
  eyeOff: 'm3 3 18 18M9.7 6.3c.7-.2 1.5-.3 2.3-.3 6.35 0 10 6 10 6a16 16 0 0 1-2.3 2.7M6.15 7.9A15.4 15.4 0 0 0 2 12s3.65 6 10 6c1.2 0 2.3-.22 3.27-.57M9.9 9.9a3 3 0 0 0 4.2 4.2',
  lock: 'M5 10h14v11H5zM8 10V7a4 4 0 1 1 8 0v3m-4 5v2',
  user: 'M20.5 12a8.5 8.5 0 1 1-17 0 8.5 8.5 0 0 1 17 0ZM15 10a3 3 0 1 1-6 0 3 3 0 0 1 6 0ZM6 18a6.1 6.1 0 0 1 12 0',
  chevron: 'm9 18 6-6-6-6',
  folder: 'M3 6a1 1 0 0 1 1-1h6l2 2h8a1 1 0 0 1 1 1v10a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V6Z',
  bookmark: 'M6 4a1 1 0 0 1 1-1h10a1 1 0 0 1 1 1v17l-6-4-6 4V4Z',
  copy: 'M8 8h11a1 1 0 0 1 1 1v11a1 1 0 0 1-1 1H8a1 1 0 0 1-1-1V9a1 1 0 0 1 1-1Zm-3 8H4a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1h11a1 1 0 0 1 1 1v1',
  mail: 'M4 5h16a1 1 0 0 1 1 1v12a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V6a1 1 0 0 1 1-1ZM3 7l9 6 9-6',
  send: 'm21 3-7 18-3.5-7.5L3 10l18-7ZM10.5 13.5 21 3',
  expand: 'M15 3h6v6m0-6-7 7M9 21H3v-6m0 6 7-7',
  shrink: 'M21 9h-6V3m0 6 7-7M3 15h6v6m0-6-7 7',
  check: 'm5 12 4 4L19 6',
  circle: 'M19 12a7 7 0 1 1-14 0 7 7 0 0 1 14 0Z',
  close: 'm6 6 12 12M18 6 6 18',
  info: 'M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0ZM12 11v5m0-8h.01',
  code: 'm8 6-6 6 6 6m8-12 6 6-6 6m-2-15-4 18',
  clock: 'M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Zm-9-5v5l3 2',
  box: 'M5 5h14v14H5zM9 9h6v6H9zM9 2v3m6-3v3M9 19v3m6-3v3M2 9h3m-3 6h3m14-6h3m-3 6h3',
  menu: 'M4 6h16M4 12h16M4 18h16',
  file: 'M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8l-6-6Zm0 0v6h6',
  arrow: 'M4 12h15m-6-6 6 6-6 6',
} as const

export type IconName = keyof typeof paths

export function Icon({ name, size = 20 }: { name: IconName; size?: number }) {
  return <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.55" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
    <path d={paths[name]} />
  </svg>
}
