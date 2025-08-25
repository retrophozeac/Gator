# Gator

Gator is a command-line RSS feed aggregator written in Go. It allows users to manage RSS feeds, follow/unfollow feeds, and browse posts from their subscribed feeds.

## Features

- **User Management**: Register new users, login, and manage multiple users
- **Feed Management**: Add RSS feeds, view all feeds, and automatically follow feeds when adding them
- **Feed Following**: Follow and unfollow specific RSS feeds
- **RSS Aggregation**: Automatically fetch and parse RSS feeds at specified intervals
- **Post Browsing**: Browse posts from your followed feeds with customizable limits
- **Database Storage**: Persistent storage using PostgreSQL with proper schema migrations

## Prerequisites

You'll need to have the following installed on your system:

- **Go 1.23.4 or later**: Download and install from [golang.org](https://golang.org/dl/)
- **PostgreSQL**: Download and install from [postgresql.org](https://www.postgresql.org/download/) or use a package manager:
  - macOS: `brew install postgresql`
  - Ubuntu/Debian: `sudo apt-get install postgresql postgresql-contrib`
  - Windows: Download installer from the official website

## Installation

### Option 1: Install using go install (Recommended)

```bash
go install github.com/retrophozeac/gator@latest
```

This will install the `gator` binary to your `$GOPATH/bin` directory (usually `~/go/bin`). Make sure this directory is in your `PATH`.

### Option 2: Build from source

1. Clone the repository:
   ```bash
   git clone https://github.com/retrophozeac/gator.git
   cd gator
   ```

2. Build the application:
   ```bash
   go build -o gator
   ```

## Setup

### 1. Set up PostgreSQL Database

1. Start PostgreSQL service:
   ```bash
   # macOS with Homebrew
   brew services start postgresql
   
   # Linux systemd
   sudo systemctl start postgresql
   ```

2. Create a database for Gator:
   ```bash
   createdb gator
   ```

### 2. Configure Gator

Create a configuration file at `~/.gatorconfig.json`:

```bash
# Create the config file
touch ~/.gatorconfig.json
```

Add the following content (update the connection string as needed):

```json
{
    "db_url": "postgres://your_username:your_password@localhost:5432/gator?sslmode=disable",
    "current_user_name": ""
}
```

**Note**: Replace `your_username` and `your_password` with your PostgreSQL credentials. If you're using a local PostgreSQL installation without a password, you can use:
```json
{
    "db_url": "postgres://your_username:@localhost:5432/gator?sslmode=disable",
    "current_user_name": ""
}
```

### 3. Run Database Migrations

Apply the database schema by running the SQL files in the `sql/schema/` directory in order:

```bash
psql -d gator -f sql/schema/001_users.sql
psql -d gator -f sql/schema/002_feeds.sql
psql -d gator -f sql/schema/003_feed_follows.sql
psql -d gator -f sql/schema/004_feeds.sql
psql -d gator -f sql/schema/005_posts.sql
```

## Quick Start

Once you have everything set up, try these commands to get started:

```bash
# Register a new user
gator register john

# Add your first RSS feed
gator addfeed "TechCrunch" "https://techcrunch.com/feed/"

# View all feeds
gator feeds

# Start the aggregator to fetch new posts (runs continuously)
gator agg 30s

# In another terminal, browse your posts
gator browse 5
```

## Usage

Gator is a command-line application. Here are the available commands:

### User Management

```bash
# Register a new user
./gator register <username>

# Login as an existing user
./gator login <username>

# List all users (current user marked with *)
./gator users

# Reset/delete all users
./gator reset
```

### Feed Management

```bash
# Add a new RSS feed (automatically follows the feed)
./gator addfeed <feed_name> <feed_url>

# List all feeds
./gator feeds

# Follow an existing feed
./gator follow <feed_url>

# Unfollow a feed
./gator unfollow <feed_url>

# List feeds you're following
./gator following
```

### Content Browsing

```bash
# Browse recent posts from your followed feeds (default: 2 posts)
./gator browse

# Browse with a specific number of posts
./gator browse <limit>
```

### RSS Aggregation

```bash
# Start the RSS aggregator with specified interval
./gator agg <duration>

# Examples:
./gator agg 1m    # Fetch feeds every minute
./gator agg 30s   # Fetch feeds every 30 seconds
./gator agg 1h    # Fetch feeds every hour
```

## Project Structure

```
├── main.go                 # Application entry point
├── commands.go             # Command system implementation
├── RSS.go                  # RSS feed fetching and parsing
├── auth_middleware.go      # Authentication middleware
├── handler_*.go            # Command handlers
├── internal/
│   ├── config/            # Configuration management
│   └── database/          # Database queries and models
├── sql/
│   ├── queries/           # SQL query definitions
│   └── schema/            # Database migration files
└── sqlc.yaml              # SQLC configuration
```

## Database Schema

The application uses PostgreSQL with the following main tables:

- **users**: User accounts and authentication
- **feeds**: RSS feed metadata
- **feed_follows**: Many-to-many relationship between users and feeds
- **posts**: Individual RSS feed items/posts

## Development

### Code Generation

This project uses `sqlc` for generating type-safe Go code from SQL queries:

```bash
sqlc generate
```

### Adding New Commands

1. Create a handler function in the appropriate `handler_*.go` file
2. Register the command in `main.go` using `commands.register()`
3. Add authentication middleware if required using `middlewareLoggedIn()`

## Dependencies

- `github.com/google/uuid` - UUID generation
- `github.com/lib/pq` - PostgreSQL driver

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test thoroughly
5. Submit a pull request
