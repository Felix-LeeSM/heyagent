#!/usr/bin/env bash
set -euo pipefail

actionlint .github/workflows/*.yml
kustomize build deploy | ruby -ryaml -e '
  objects = STDIN.read.split(/^---$/).reject { |s| s.strip.empty? }.map { |s| YAML.safe_load(s) }
  abort unless objects.map { |o| o.fetch("kind") }.sort == %w[Deployment Service]
  service = objects.find { |o| o["kind"] == "Service" }.fetch("spec")
  pod = objects.find { |o| o["kind"] == "Deployment" }.dig("spec","template")
  abort unless service["type"] == "ClusterIP" && !service["externalIPs"]
  abort unless service["selector"] == pod.dig("metadata","labels")
  abort unless service["ports"] == [{"name"=>"http","port"=>8080,"targetPort"=>"http"}]
  spec = pod.fetch("spec")
  abort unless spec.dig("securityContext","runAsNonRoot") == true
  abort if spec["hostNetwork"] || spec["automountServiceAccountToken"] != false
  abort unless spec.fetch("containers").length == 1
  app = spec["containers"].first
  abort unless app["ports"] == [{"containerPort"=>8080,"name"=>"http"}]
  abort unless app.dig("readinessProbe","httpGet","path") == "/healthz"
  abort unless app.dig("securityContext","allowPrivilegeEscalation") == false
'
go test -race -tags release ./web ./cmd/heyagent
golangci-lint run --build-tags release ./web ./cmd/heyagent
python3 tests/release_test.py
