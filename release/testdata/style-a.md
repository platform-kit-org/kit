---
title: pk-metal v0.2.0
description: A security fix for the terminal output, and changes to flags and admission policies.
slug: project/releases/v0.2.0
---

This release has a security fix for the terminal output of pk-metal. It also changes command-line flags and the admission policies. The steps are in "Before you upgrade".

## Before you upgrade

- Change scripts: `backup get -o` is now `--to-file`, `backup decrypt -o` is now `--plaintext-file`, and `boot --force-restart` is gone (use `--yes`). Each long flag needs two dashes.
- Check the alerts that read manager logs. Each line is JSON now, and the info lines that repeated the audit trail are gone.
- After you apply the new manifests, delete the policies `talosrollout-approval`, `endpointprofile-guard`, `etcdbackuppolicy-guard` and `taloscluster-credentials-guard`.
  The policy `admin-guard` has their rules. [Upgrade the operator](https://metal.platform-kit.org/operate/day-2/upgrade-operator/)
- Install the shell completion again: `pk-metal completion <shell> --help`.

## Security

- pk-metal escapes text from BMCs and clusters before it prints it. Before, a BMC could put control sequences into a serial number or a message, for example to write to your clipboard.

## What changes for you

- `pk-metal status` fails when it may not read rollouts or backup policies. Before, it showed none and gave code 0.
- `check`, `inventory` and `boot` refuse an empty BMC password when `--user` is set.

## New

- `status` and `top` show the step of a running operation and what it waits for.

## Fixed

- `pk-metal pivot` copies each object as an identity that the copied policies accept.

All changes: [v0.1.0...v0.2.0](https://github.com/platform-kit-org/metal/compare/v0.1.0...v0.2.0)
