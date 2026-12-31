# Proposal: optional safety-relevance pilot

Status: proposed for discussion in [issue #837](https://github.com/ossf/criticality_score/issues/837).

## Purpose and scope

Explore whether evidence of use in a safety-relevant system helps consumers
prioritize review alongside a project's criticality score. The pilot would
collect external assessments as separate annotations. It proposes no changes to
the score formula, weights, signal collectors, CLI output, or public datasets.

Safety relevance depends on a component's role in a particular system. A project
may have different assessments for different versions, configurations, and uses.
An annotation is neither a project-wide safety rating nor evidence of
certification. Vulnerability severity and ecosystem importance remain separate
inputs to a consumer's review.

## Minimum evidence for a pilot record

Each assessment should contain the following information before reviewers treat
it as actionable:

| Information | Purpose |
| --- | --- |
| Stable assessment identifier and revision | Track updates and superseded records. |
| Repository URL and exact component version or commit; package identifier when available | Resolve the assessed component and map it to a project without extending the claim to other versions. |
| System context, component role, configuration, and scope boundaries | Explain where the component is used and what the assessment covers. |
| Source event or record and its identifier | Identify the release, change, vulnerability, or other event that triggered review. |
| Assessment author or organization, assessment date, and reviewer | Attribute the claim and record who checked its evidence. |
| Relevance conclusion and rationale | Use `relevant`, `not_relevant`, or `unknown`, scoped to the stated system context. |
| Impact analysis status and reference | Distinguish `required`, `in_progress`, `complete`, and `undetermined`; link the analysis when available. |
| Evidence references with immutable revisions or content digests where possible | Let an authorized reviewer inspect the basis of the assessment. |
| Review date or revalidation trigger | Identify when the assessment needs another review. |

Where available, include impacted, added, modified, and removed elements;
verification results; safety integrity context and its source; and decisions
such as approval, rejection, no action, delegation, or follow-up. An integrity
level must retain its system and standards context rather than being converted
to a numeric score weight.

Missing evidence produces an `unknown` or incomplete assessment. Absence of a
record does not imply `not_relevant`. A completed impact analysis does not by
itself imply acceptance of the component or resolution of its findings.

## Representation and exchange

For the initial pilot, keep assessments in an external, versioned collection.
Join records to criticality results by repository URL while retaining the exact
component identifier, version, and system context. Display the assessment
reference and review status alongside the existing score in the pilot report.
Do not collapse multiple contexts into a repository-wide boolean.

Accept a documented external assessment with the minimum evidence above. Where
Eclipse tooling can export SPDX Functional Safety / SRAC-style data, retain the
original output and record the tool version, model version, document identifier,
and relevant element identifiers. The issue references these model proposals:

- [AnalysisTrigger and SystemImpactAnalysis](https://github.com/spdx/spdx-3-model/pull/1442)
- [SRAC examples and guidance](https://github.com/spdx/spdx-3-model/pull/1443)
- [Decision model](https://github.com/spdx/spdx-3-model/pull/1458)

These links provide discussion context; this proposal does not select a final
SPDX schema or claim interoperability. Review the selected model revision and
actual exports before defining a field mapping. Preserve unmapped source data
and report mapping gaps explicitly.

An attestation could later carry an assessment reference and digest. Authenticity
and integrity of a document would still need to be distinguished from the
correctness of its safety claims. Selecting a predicate or adding verification
to CI/CD is outside this initial pilot.

## Review and false-positive controls

- Require evidence of actual use and an explanation of the component's role.
  Industry keywords, repository topics, dependency presence, and CVE severity
  alone are insufficient to establish safety relevance.
- Keep direct and transitive dependencies scoped to their documented system
  roles. Do not propagate relevance to every dependency or every upstream user.
- Have a reviewer check component identity, evidence accessibility, provenance,
  and scope. Label unreviewed submissions and exclude them from actionable pilot
  findings until reviewed.
- Retain conflicting assessments with their contexts and provenance. Record
  disagreements for review rather than choosing the strongest claim.
- Mark outdated records for revalidation after relevant component, configuration,
  or system changes. Retain revision history and reasons for corrections.
- Publish only evidence approved for public sharing. If necessary evidence cannot
  be inspected by pilot reviewers, report the assessment as unverifiable rather
  than inferring a conclusion from it.

## Proposed pilot procedure

1. Agree with interested maintainers and assessment providers on a small sample
   (for example, three to five components), evidence access, and reviewers. Include
   a documented relevant use, a reviewed non-relevant use, and an unknown case.
   Where feasible, include the same component in two different system contexts.
2. Obtain concrete Eclipse-generated exports or equivalent external assessments
   from participants. Record their provenance and versions. No real assessment
   output or confirmed pilot participants are supplied by this proposal.
3. Map each record to the minimum evidence checklist, retaining original output.
   Document unresolved identifiers, missing evidence, and model mapping gaps.
4. Have a second reviewer independently check each record's relevance conclusion
   and whether impact analysis is required. Record agreement and disagreements,
   review effort, and any corrections.
5. Produce a report showing the existing criticality score, its calculation date
   and configuration, and the separate contextual assessment. Compare review
   priorities with and without the annotations, explaining any differences.
6. Share findings in issue #837 for maintainer review before proposing an
   implementation, schema, data publication, or scoring change.

## Evaluation and next decision

The report should include counts of submitted, complete, reviewable, conflicting,
and outdated records; identifier mapping success; reviewer agreement; and effort
per assessment. Describe false-positive examples, missed relevant uses found
during review, evidence access limitations, and any priority changes supported
by the evidence. A small sample cannot establish ecosystem-wide accuracy.

Proceed to an implementation proposal only if reviewers can trace actionable
claims to a specific component and system context, reproduce the evidence
mapping, and explain useful prioritization changes. Otherwise, document the
missing evidence or model changes needed and revise or stop the pilot. Thresholds
for a larger study and ownership of ongoing updates remain maintainer decisions.

Questions for that review include who maintains and disputes assessments, how
revalidation is funded, whether SPDX exports preserve the required context, and
whether a separate annotation remains more useful than a scoring input.
