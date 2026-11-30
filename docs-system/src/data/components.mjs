// The components of platform-kit, in the order of the switcher in the header of each
// site (src/components/overrides/HeaderTabs.astro). `component` in site.yaml names the
// entry that is the site itself. A component without a site links to its repository.
export const home = { name: 'platform-kit', url: 'https://platform-kit.org/' };

export const components = [
  { id: 'metal', name: 'pk-metal', url: 'https://metal.platform-kit.org/', about: 'Installs Talos Linux on bare-metal servers through their BMCs.' },
  { id: 'lab', name: 'pk-lab', url: 'https://lab.platform-kit.org/', about: 'The virtual lab: simulated BMCs and virtual machines on one computer.' },
  { id: 'kit', name: 'kit', url: 'https://github.com/platform-kit-org/kit', about: 'The parts that all components share.' },
  { id: 'net', name: 'pk-net', url: 'https://github.com/platform-kit-org/net', about: 'The network layer (planned).' },
];
