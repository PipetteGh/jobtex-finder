FROM mcr.microsoft.com/playwright:v1.51.1-noble AS base
WORKDIR /app
COPY package.json package-lock.json* ./
RUN npm install --no-audit --no-fund
COPY tsconfig.json ./
COPY src ./src
RUN npm run build && mkdir -p /app/data
ENV NODE_ENV=production
ENV BROWSER_BIND_ADDR=0.0.0.0
ENV BROWSER_PORT=9388
ENV BROWSER_HEADLESS=true
ENV JOBTEX_DATA_DIR=/app/data
EXPOSE 9388
HEALTHCHECK --interval=15s --timeout=5s --start-period=15s --retries=5 \
  CMD curl -fsS http://127.0.0.1:9388/health || exit 1
CMD ["node", "dist/index.js"]
