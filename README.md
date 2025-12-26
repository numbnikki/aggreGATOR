# aggreGATOR 🐊

A Command Line RSS Feed Aggregator built using Go, Postgres, Goose, and SQLC.

## Features
- **Multi User Support**
- **Create and manage custom RSS feeds**
- **Automatic feed updates**
- **User authentication and authorization**
- **Customizable feed settings**
- **User-friendly command line interface**
- **Error handling and logging**
- **Easy deployment and configuration**
- **Follow feeds curated by other users**

## Prerequisites
- **Go**: Ensure you have Go installed (version 1.16 or higher).
- **Postgres**: Install PostgreSQL for the database.

## Configuration
1. Create a `.gatorconfig.json` file in your home directory.
2. Create a PostgreSQL database.

```json
{
    "db_url": "postgres://username:password@localhost:5432/databasename?sslmode=disable"
}
```

## Installation
1. Clone the repository:
   ```bash
   git clone https://github.com/<org>/aggreGATOR.git
   cd aggreGATOR
   ```
2. Install dependencies:
   ```bash
   go install
   ```
3. Build the project:
   ```bash
   go build
   ```
4. Run the application:
   ```bash
   ./aggreGATOR
   ```

## Usage

To run the app, use the following command:

```bash
./aggreGATOR
```

### Common Commands
- `login <username>`: Log in to your account.
- `register <username>`: Create a new user account.
- `reset`: Reset your database.
- `users`: List all users.
- `agg <time interval>`: Aggregate feeds.
- `addfeed <feed name> <url>`: Add a new RSS feed (requires login).
- `feeds`: List all your feeds.
- `follow <url>`: Follow a feed (requires login).
- `following`: List feeds you are following (requires login).
- `unfollow <url>`: Unfollow a feed (requires login).
- `browse <limit default=2>`: Browse your aggregated posts (requires login).

**Example:**
```bash
./aggreGATOR register numbnikki
./aggreGATOR addfeed MyFeed https://example.com/rss
```

## Future Updates
- **Containerization**: Implement Docker support for easier deployment and management.
- **Pagination**: Introduce pagination for browsing aggregated posts for a better user experience.
- **TUI (Text User Interface)**: Develop a TUI for a more interactive command-line experience.
- **Password Protection for Login**: Enhance security by implementing password authentication for user login.

## Acknowledgments
- [Boot.dev](https://www.boot.dev/dashboard)