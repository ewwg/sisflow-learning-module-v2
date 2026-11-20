# ContentBundle validation

The course validator (`go run ./cmd/validate ...`) validates a `CourseBundle` and must not be used for ContentBundle files.

From the repository root, validate a ContentBundle with:

```powershell
npm --prefix packages/contract run build
npm --prefix packages/validator run build
node packages/validator/scripts/validate-content-bundle.mjs learning/content/skirt-silhouette-identification.json
```

The command runs two layers in order:

1. `ContentBundleSchema.safeParse` validates the strict Zod schemas and their local constraints.
2. `validateContentBundle` validates cross-entity references, published content availability, mechanic capabilities, and prerequisite cycles.

Exit codes: `0` valid, `1` validation failure, `2` input/usage error.

The skirt bundle is an initial content proposal. The level descriptions for levels 2–5 are definitions of intended progression, not evidence that published exercises for those levels already exist. The bundle intentionally advertises `single_choice` only through level 1.
