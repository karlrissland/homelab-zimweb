{{- define "zimweb.fullname" -}}
{{- printf "%s-%s" .Release.Name .Chart.Name | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "zimweb.selectorLabels" -}}
app.kubernetes.io/name: zimweb
app.kubernetes.io/instance: {{ .Release.Name | quote }}
{{- end -}}

{{- define "zimweb.labels" -}}
{{ include "zimweb.selectorLabels" . }}
app.kubernetes.io/managed-by: {{ .Release.Service | quote }}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | quote }}
{{- end -}}

{{- define "zimweb.validate" -}}
{{- $_ := required "nfs.server is required" .Values.nfs.server -}}
{{- $_ := required "nfs.exportPath is required" .Values.nfs.exportPath -}}
{{- if not (hasPrefix "/" .Values.nfs.exportPath) }}{{ fail "nfs.exportPath must be absolute" }}{{ end -}}
{{- $path := required "archive.relativePath is required" .Values.archive.relativePath -}}
{{- if or (eq (trim $path) "") (hasPrefix "/" $path) (contains "\\" $path) (contains "://" $path) (regexMatch "^[A-Za-z]:/" $path) -}}
{{ fail "archive.relativePath must be a nonempty relative POSIX path" }}
{{- end -}}
{{- range splitList "/" $path -}}
{{- if eq . ".." }}{{ fail "archive.relativePath must not escape the NFS export" }}{{ end -}}
{{- end -}}
{{- $_ := required "image.repository is required" .Values.image.repository -}}
{{- if contains "://" .Values.image.repository }}{{ fail "image.repository must not be a URL" }}{{ end -}}
{{- if not .Values.image.digest -}}
{{- $_ := required "image.tag or image.digest is required" .Values.image.tag -}}
{{- else if not (regexMatch "^sha256:[a-f0-9]{64}$" .Values.image.digest) -}}
{{ fail "image.digest must be a sha256 digest" }}
{{- end -}}
{{- if .Values.ingress.enabled -}}
{{- $_ := required "ingress.host is required when ingress is enabled" .Values.ingress.host -}}
{{- end -}}
{{- end -}}

{{- define "zimweb.image" -}}
{{- if .Values.image.digest -}}
{{- printf "%s@%s" .Values.image.repository .Values.image.digest -}}
{{- else -}}
{{- printf "%s:%s" .Values.image.repository .Values.image.tag -}}
{{- end -}}
{{- end -}}
