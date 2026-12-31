---
name: cloud-aws
description: 'Invoke for authorized cloud/K8s audits (AWS/Azure/GCP/Kubernetes): enumeration, IAM privesc, metadata, buckets.'
---

# Cloud / K8s

## Fluxo
1. Credenciais: env, `~/.aws/credentials`, `~/.config/gcloud`, `~/.azure`, CI/CD, S3/tfstate, JS/APK, metadata SSRF.
2. AWS: `aws sts get-caller-identity`; `cloudfox aws all-checks`; `scoutsuite aws`; `pmapper`; `enumerate-iam`; S3 (`s3scanner`, `cloud_enum`).
3. Azure: ROADtools/AzureHound; managed identity `Metadata: true`.
4. GCP: metadata token; `gcloud`; actAs; buckets.
5. K8s: `kubectl auth can-i --list`, SA token, `kube-hunter`, `kube-bench`, `cdk`/`peirates`.
6. Privesc IAM: PassRole/RunInstances/AssumeRole chains; `cloudfox`/`pmapper`; cuidado com throttle (429).
## Evidência
Recurso/permissão obtida + comando/saída; sem exfil.
