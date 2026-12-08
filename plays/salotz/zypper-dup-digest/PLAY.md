---
apiVersion: plaze/v1alpha1
kind: Play
namespace: salotz
name: zypper-dup-digest
title: OS upgrade digest (zypper)
description: Run a read-only zypper dup listing if possible and write a human digest of major package and subsystem moves. Never apply the upgrade.
keywords:
  - ops
  - opensuse
version: 0.1.0
runtime: acp
mode: one-shot
timeout: 300
models:
  - id: gpt-4.1-mini
    provider: openai
    role: preferred
  - id: default
    provider: agent
    role: fallback
examples:
  - command: plz run zypper-dup-digest
    description: Digest what zypper dup would change
  - command: plz run zypper-dup-digest --dry-run
    description: Show the launch plan
---

This play is a **read-only** OS upgrade digest for an openSUSE-shaped host.

Goal: help a human decide whether to run `zypper dup`. You must **not** apply the upgrade.

Procedure:

1. Detect whether `zypper` exists. If not, say this host is not the target and stop.
2. Try a dry-run listing, in order, stopping at the first that works:
   - `zypper --non-interactive --quiet dup --dry-run`
   - `sudo -n zypper --non-interactive --quiet dup --dry-run` (non-interactive sudo only)
3. If both fail for auth, print the exact command the human should run and stop. Do not prompt for a password. Do not open a root shell.
4. From the listing, write a digest with:
   - count of packages to upgrade / install / remove
   - major themes (kernel, Mesa, systemd, desktop, toolchain, browsers)
   - packages that look breakage-prone
   - a one-line recommendation (review / wait / looks routine)
5. Do not run `zypper dup` without `--dry-run`. Do not vendor-change, remove, or dist-upgrade for real.

Optional argument $ARGUMENTS may be extra context from the human (for example "focus on Mesa").
