---
type: Agent Guide
title: deploy Guide
description: Generic Kustomize resources for the Hey Agent application.
tags: [agent-guide, deploy]
---

# deploy Guide

Keep `deploy/kustomization.yaml` portable. Only the private operations
repository supplies Ingress, the production namespace and the release digest.
Run `scripts/ci/release.sh` after building the embedded web assets.
