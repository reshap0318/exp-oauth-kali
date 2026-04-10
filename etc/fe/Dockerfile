FROM node:20-alpine

WORKDIR /app

# Install yarn
RUN npm install -g yarn

# Copy package files
COPY package.json yarn.lock ./
RUN yarn install --frozen-lockfile

# Copy source code
COPY . .

# Expose port
EXPOSE 5173

# Run development server
CMD ["yarn", "dev", "--host=0.0.0.0"]
