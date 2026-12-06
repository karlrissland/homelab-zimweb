<!--
Sync Impact Report
Version change: unratified scaffold -> 1.0.0 (initial adoption)
Modified principles: undefined template slots replaced with:
- I. Direct ZIM Access
- II. Household-Scale Simplicity
- III. Containerized Kubernetes Deployment
- IV. Verified Archive Serving
- V. Documentation as a Deliverable
Added sections: Project Scope and Constraints; Development Workflow and Quality Gates
Removed sections: none
Follow-up TODOs: none
This report is review scratch material; remove it before committing the constitution.
-->
# Homelab ZIM Web Constitution

## Core Principles

### I. Direct ZIM Access

The application MUST serve web content directly from a ZIM archive without requiring full archive
extraction or decompression into a separate content tree. On-demand decompression of archive blocks
by the ZIM reader is permitted. Archives MUST remain read-only, and content access MUST NOT require
loading the entire archive into memory. This preserves the usefulness of the approximately 200 GB
Project Gutenberg English-language archive without duplicating its contents.

### II. Household-Scale Simplicity

Design and acceptance criteria MUST target homelab and family use with up to four concurrent users.
Implementations MUST favor the simplest design that meets that scope. Distributed services,
additional infrastructure, and performance optimizations MUST have a documented need supported by
requirements or measured behavior. Large archive size MUST still be handled correctly; modest
concurrency is not permission to copy or load the entire archive.

### III. Containerized Kubernetes Deployment

The application MUST be packaged as a container and support deployment to a Kubernetes cluster.
The ZIM archive MUST be supplied as externally mounted, read-only data rather than embedded in the
container image. Archive location and deployment-specific settings MUST be configurable without
changing application source. The documented deployment MUST define storage access, startup
requirements, and a way to verify application readiness.

### IV. Verified Archive Serving

Changes to archive access or web serving MUST include focused verification of the affected behavior
using a representative ZIM fixture or a documented reproducible integration check. Verification
MUST cover content retrieval, dependent assets and internal links where applicable, and explicit
errors for missing or unreadable archives and missing entries. Archive-serving acceptance MUST
include a check against the intended large archive and four concurrent users before declaring it
ready for household use. Failures MUST be visible in responses or operational logs, not disguised
as successful content delivery.

### V. Documentation as a Deliverable

Documentation MUST explain local setup, configuration, archive mounting, container operation,
Kubernetes deployment, and troubleshooting as those capabilities are introduced. Changes affecting
these instructions MUST update them in the same change. Architecture and workflow diagrams MUST
use Mermaid and MUST reflect implemented behavior rather than planned capabilities presented as
complete. Documentation is part of delivery because household operators need to maintain the
application without relying on undocumented developer knowledge.

## Project Scope and Constraints

Homelab ZIM Web is a web application for reading content stored in ZIM web archives. Its initial
content source is the approximately 200 GB Project Gutenberg English-language books archive.
The supported use case is a family homelab, with up to four simultaneous users, deployed as a
container in Kubernetes.

Archive-serving behavior MUST be based on ZIM capabilities rather than special cases for individual
books. The archive MUST remain separate from application releases. Technology choices are not
fixed by this constitution; their suitability for direct ZIM access, container operation, and
household maintenance MUST be documented before adoption.

Public internet hosting, large-scale multi-tenancy, and high-concurrency optimization are outside
the initial scope. Expanding that scope MUST be explicitly approved and reconciled with the
household-scale principle before implementation.

## Development Workflow and Quality Gates

Feature specifications and implementation plans MUST identify applicable constitutional rules and
the acceptance checks that demonstrate compliance. Changes MUST remain focused on the approved
feature rather than adding speculative infrastructure or unrelated improvements.

Before a change is accepted, reviewers MUST check archive immutability, direct-access behavior,
deployment compatibility, relevant verification results, and documentation accuracy. Applicable
existing tests, build checks, and linters MUST pass. If a required check cannot be run, the
limitation MUST be recorded and the affected capability MUST NOT be described as verified.

Changes to container configuration, archive mounting, or startup behavior MUST be checked through
the documented container workflow. Changes to Kubernetes deployment instructions or artifacts
MUST be checked in Kubernetes before those changes are described as deployment-verified.

## Governance

This constitution governs project specifications, plans, implementation, and review. Conflicts
MUST be resolved by changing the proposed work or approving a constitutional amendment before
accepting noncompliant work.

Amendments MUST document the proposed rule changes, rationale, impact on existing behavior and
artifacts, and any required migration. The project maintainer MUST approve amendments. Applicable
existing requirements MUST be preserved unless their removal or redefinition is explicitly approved.

Versions MUST follow semantic versioning: MAJOR for incompatible principle removals or
redefinitions, MINOR for new principles or materially expanded guidance, and PATCH for
non-semantic clarifications or corrections. The original ratification date MUST be preserved;
the last-amended date MUST change when an amendment is made.

Every specification, plan, and change review MUST assess compliance with the current constitution.
The temporary Sync Impact Report MUST identify version changes and deferred governance questions
for amendment review and MUST be removed before committing the amended constitution.

**Version**: 1.0.0 | **Ratified**: 2026-12-05 | **Last Amended**: 2026-12-05
