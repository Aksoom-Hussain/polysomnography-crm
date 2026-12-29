# PSG Manager: one image for the web server, the queue worker and the migrations.
# Build and run it with compose.yaml in the project folder.

FROM node:24-bookworm-slim AS frontend
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY vite.config.ts tsconfig.json ./
COPY resources ./resources
COPY public ./public
RUN npm run build

FROM golang:1.27-bookworm AS backend
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /psg-manager .

FROM python:3.12-slim-bookworm
# LightGBM, which stages the sleep, needs the OpenMP runtime.
RUN apt-get update && apt-get install -y --no-install-recommends libgomp1 && rm -rf /var/lib/apt/lists/*
WORKDIR /srv/psg
COPY analysis/requirements.txt analysis/constraints.txt ./analysis/
RUN pip install --no-cache-dir --disable-pip-version-check -r analysis/requirements.txt -c analysis/constraints.txt

COPY analysis/*.py ./analysis/
COPY docs/aasm/aasm-v3.json ./docs/aasm/
COPY docs/thesis/thesis-protocol.json ./docs/thesis/
COPY --from=frontend /src/public ./public
COPY --from=backend /psg-manager ./psg-manager

# A new volume takes the owner of this folder, so the app can write to it without being root.
RUN useradd --uid 1000 --create-home psg \
    && mkdir -p storage/app/private storage/app/public storage/edf storage/framework storage/logs \
    && chown -R psg:psg storage && chmod -R go-rwx storage
USER psg
ENV APP_BASE_PATH=/srv/psg \
    ANALYSIS_PYTHON=/usr/local/bin/python \
    NUMBA_CACHE_DIR=/tmp/numba \
    MPLCONFIGDIR=/tmp/matplotlib \
    PYTHONDONTWRITEBYTECODE=1 \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000
EXPOSE 8000
ENTRYPOINT ["./psg-manager"]
