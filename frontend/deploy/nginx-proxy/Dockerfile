# Public edge nginx: proxies browser traffic to SPA container + golang API (no Vue build).
FROM nginx:1.26-alpine

COPY deploy/nginx-proxy/ssl-params.conf /etc/nginx/ssl-params.conf
COPY deploy/nginx-proxy/nginx.conf /etc/nginx/nginx.conf
COPY deploy/nginx-proxy/conf.d/ /etc/nginx/conf.d/

EXPOSE 80 443
