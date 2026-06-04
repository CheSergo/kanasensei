# Pre-built SPA only: Vite → static files served by nginx (internal container; no public ports).
FROM node:22-alpine AS build

WORKDIR /app

COPY package.json package-lock.json* ./
RUN npm ci --ignore-scripts

COPY . .

ARG VITE_API_URL=https://api.kanasensei.ru
ENV VITE_API_URL=${VITE_API_URL}

RUN npm run build

FROM nginx:1.26-alpine

COPY deploy/frontend/nginx-spa.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html

EXPOSE 80
