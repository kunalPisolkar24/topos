# config — the per-service config plane as code

One Terraform root, run once per service by a driver (Orbit wiring pending).
It seeds the service's runtime configuration onto AWS:

- **Secret blob** — the `blob` map as one JSON version on Secrets Manager at
  `topos/<service_slug>/secrets`
- **SSM parameters** — every `ssm_parameters` entry as a plain `String`
  parameter under `/topos/<service_slug>/<KEY>`

The two planes are disjoint by design: a key lives in the blob or in SSM,
never both. Every name derives from `var.service_slug`.

## Inputs

| Variable | Required | Purpose |
|----------|----------|---------|
| `service_slug` | yes | Lowercase slug every derived name comes from, e.g. `content` |
| `blob` | no | Secret key/values seeded as the JSON blob (sensitive) |
| `ssm_parameters` | no | Non-secret config seeded as SSM parameters |
| `secret_recovery_window` | no (default `0`) | Secrets Manager recovery window in days: `0` for emulator/dev, `7`–`30` for prod |
| `emulator_endpoint` | no (default null) | Non-empty = emulator plane (Floci/LocalStack); empty = real AWS |
| `aws_region` | no (default `ap-southeast-2`) | AWS region |

## Outputs

| Output | Carries |
|--------|---------|
| `secret_name` | `topos/<slug>/secrets` — the name runtime reads target |
| `ssm_parameter_prefix` | `/topos/<slug>/` |
| `ssm_parameter_names` | Full names of the seeded SSM parameters, sorted |

## Run it

Values are supplied by the driver — there is no values file in this
directory. The backend is partial (`backend "s3" {}`): plane runs always go
through the driver with its backend file, never a bare `init`.

The offline gate needs no plane and no credentials:

```bash
cd iac/config
make fmt init validate test   # format check, offline init, validate, mocked tests
```
