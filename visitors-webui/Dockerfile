# Build stage
FROM node:18-alpine AS builder

WORKDIR /app
COPY package*.json ./
RUN npm install
COPY . .
RUN npm run build

# Production stage - use unprivileged nginx
FROM nginxinc/nginx-unprivileged:alpine

# Copy built React app to nginx html directory
COPY --from=builder /app/build /usr/share/nginx/html

# Copy nginx config
COPY nginx.conf /etc/nginx/nginx.conf

# Copy entrypoint script
COPY entrypoint.sh /entrypoint.sh

# Switch to root to set permissions, then back to nginx user
USER root
RUN chmod +x /entrypoint.sh && chown nginx:nginx /entrypoint.sh
USER nginx

# Expose port 3000
EXPOSE 3000

# Environment variable to control startup delay (default 40s)
ENV STARTUP_DELAY=40

# Use custom entrypoint
ENTRYPOINT ["/entrypoint.sh"]
