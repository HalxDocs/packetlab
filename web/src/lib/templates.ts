import type { ScenarioFile } from '../types'

export interface ScenarioTemplate {
  id: string
  name: string
  blurb: string
  scenario: ScenarioFile
}

export const TEMPLATES: ScenarioTemplate[] = [
  {
    id: 'direct-link',
    name: 'Direct link',
    blurb: 'Two hosts connected by one link, one ping.',
    scenario: {
      schemaVersion: '1.0',
      id: 'direct-link',
      name: 'Direct link',
      seed: 42,
      nodes: [
        {
          id: 'host-a',
          kind: 'host',
          name: 'Host A',
          interfaces: [{ id: 'host-a:eth0', address: '10.0.1.10/24' }],
          routes: [{ network: '10.0.1.0/24', interface: 'host-a:eth0' }],
        },
        {
          id: 'host-b',
          kind: 'host',
          name: 'Host B',
          interfaces: [{ id: 'host-b:eth0', address: '10.0.1.20/24' }],
          routes: [{ network: '10.0.1.0/24', interface: 'host-b:eth0' }],
        },
      ],
      links: [
        { id: 'link-direct', a: 'host-a:eth0', b: 'host-b:eth0', delayMs: 1 },
      ],
      actions: [{ atMs: 0, kind: 'send_ping', from: 'host-a', to: '10.0.1.20' }],
    },
  },
]

export function templateByID(id: string): ScenarioTemplate | undefined {
  return TEMPLATES.find((template) => template.id === id)
}
