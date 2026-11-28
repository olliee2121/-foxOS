# O-foxOS source edition

O-foxOS is the open customization kit sharing the olfoxOS Linux base, core services, UI toolkit, permission framework and application formats. It deliberately ships **no official installer ISO**.

Use this source tree to create a branded derivative: edit `branding/`, `packages/`, `services/`, `shell/` and `profiles/`, then build a derivative image using the KIWI development environment. The build kit validates the profile and source before invoking image composition.

O-foxOS derivatives must retain upstream license notices, publish source for covered modifications, and define their own signing keys, update repository, boot branding and security policy. The upstream olfoxOS signing keys are never included.
