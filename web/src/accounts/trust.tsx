// The trust page (accounts-design §3, B9; platform-plan §8.5, §8.7, §8.8): what archdoc receives from a
// private repository's CI, who reads it, how long it is kept, and what isn't archdoc's to control. Public,
// signed in or not. Every claim here is one the code holds to, and the tests prove.

import { AuthPage, H, P, Q, Row, Rows, Section } from './ui'
import { me } from '../hosted'
import { useEffect, useState } from 'react'
import { AppPage } from './ui'

export function Trust() {
  const [signedIn, setSignedIn] = useState<boolean>()
  useEffect(() => void me().then((m) => setSignedIn(m.signed_in)), [])
  const Frame = signedIn ? AppPage : TrustFrame
  return (
    <Frame>
      <Q>What does archdoc receive from a private repository?</Q>
      <H big>
        Your code never leaves your CI. We receive one file that describes your architecture, with short excerpts it cites. Download it from any run and read exactly
        what we got.
      </H>

      <Section>What happens</Section>
      <ol className="acc-steps">
        <li>Your CI runs archdoc on its own checkout, offline. archdoc writes one file, the record, and keeps it as an artifact of the run.</li>
        <li>A second job, which checks nothing out, asks your CI for a token made for archdoc alone, and sends the record with it.</li>
        <li>archdoc checks the token against your provider’s published keys, the project it names against the repository the token proves, and the record field by field. Anything else is refused, and the job says why.</li>
        <li>archdoc builds the documentation from the record alone, locks it with your organisation’s own key, and shows it to your organisation’s people.</li>
      </ol>

      <Section>What the record holds</Section>
      <P>
        The architecture archdoc read — its parts, how they connect, its ways in, its data — with the coverage report, the documents archdoc wrote, what your rules.yaml
        did and which of your own sections exist (their names, never their contents), the commit, the repository’s address, and how you arranged the diagrams.
      </P>
      <P>It never holds whole files, function bodies, your history, or the raw facts archdoc extracted while reading.</P>

      <Section>Where your own words appear</Section>
      <P>Four fields carry text from your repository, each cut at 300 characters. Everything else is names, paths and line numbers, and archdoc’s own sentences.</P>
      <Rows>
        <Row label={<span className="mono">description</span>} sub="The root manifest’s own description of what the repository is for." />
        <Row label={<span className="mono">nodes[].description</span>} sub="Each package’s description, from its manifest or its docstring’s first line." />
        <Row label={<span className="mono">entries[].summary</span>} sub="A route’s one-line summary, where the code gives one." />
        <Row label={<span className="mono">unresolved[].what</span>} sub="A call archdoc couldn’t follow, as written in the code: the one field that holds code itself." />
      </Rows>
      <P small>Names appear too: of services, routes, tables and their columns, classes and methods, packages, with their paths and line numbers.</P>

      <Section>Who reads it</Section>
      <Rows>
        <Row label="Your organisation" sub="Its Owners, Admins and Members read every project; a Guest reads the one project they were invited to. No one else: to anyone without access, a private project looks like nothing at all." />
        <Row label="The AI that explains it" sub="archdoc sends the architecture alone — never the record’s documents — to Anthropic’s API, to write the explanation. archdoc pays for it, and everything it wrote is marked as written by AI." />
        <Row label="archdoc’s platform" sub="Opens the record to build and serve the documentation, with your organisation’s key, and keeps it locked otherwise." />
      </Rows>

      <Section>How it is kept</Section>
      <Rows>
        <Row label="Locked per organisation" sub="Every record, explanation and page is sealed with your organisation’s own key. Deleting the organisation deletes its key: every copy, backups included, can no longer be opened." />
        <Row label="A project’s versions" sub="While the project exists. A deleted project is read-only for 30 days, then gone with every version." />
        <Row label="An organisation deleted" sub="At once, everything in it." />
        <Row label="An account deleted" sub="At once: its sessions, ways in and memberships." />
        <Row label="Sign-in links and invites" sub="Until used or expired, kept only as a hash." />
        <Row label="Sessions" sub="Until they end: 14 days unused, 30 in all. Kept only as a hash." />
        <Row label="The audit log" sub="12 months." />
        <Row label="Logs" sub="Never a token, a record, or a request’s body." />
        <Row label="Export" sub="An Owner or an Admin downloads every version’s record and documentation, at any time." />
      </Rows>

      <Section>What isn’t ours to control</Section>
      <Rows>
        <Row label="Who can push" sub="A publish is as trustworthy as push access to the repository: anyone who can change its workflow can publish to its project." />
        <Row label="Your runner" sub="The CI’s runner is yours. archdoc needs no network to read your code; you can block the generate job’s network — StepSecurity’s harden-runner, or your provider’s equivalent." />
        <Row label="Bitbucket" sub="Its token names repositories by UUID, not by name: a project binds at its first publish from the workspace it names." />
        <Row label="Self-managed CI" sub="Self-managed GitLab and other CI systems aren’t taken yet." />
      </Rows>
    </Frame>
  )
}

function TrustFrame({ children }: { children: React.ReactNode }) {
  return (
    <AuthPage>
      <div className="acc-trust">{children}</div>
    </AuthPage>
  )
}
