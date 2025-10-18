# Jeannie Setup Guide

This guide explains how to set up the two-repository structure for the Jeannie project.

## Repository Structure

You'll need **two separate repositories**:

1. **jeannie** - The CLI tool (this repo)
2. **jeannie-rules** - Rule definitions repository

## Repository 1: jeannie (CLI Tool)

### Setup

```bash
# Initialize Git repository
git init
git add .
git commit -m "Initial commit: Jeannie CLI tool"

# Create GitHub repository and push
gh repo create jeannie-cli --public --source=. --push
```

### Release Process

To make the `install.sh` script work, you'll need to create releases with binaries:

```bash
# Build for multiple platforms
GOOS=linux GOARCH=amd64 go build -o jeannie-linux-amd64
GOOS=linux GOARCH=arm64 go build -o jeannie-linux-arm64
GOOS=darwin GOARCH=amd64 go build -o jeannie-darwin-amd64
GOOS=darwin GOARCH=arm64 go build -o jeannie-darwin-arm64

# Create a release
gh release create v0.1.0 \
  jeannie-linux-amd64 \
  jeannie-linux-arm64 \
  jeannie-darwin-amd64 \
  jeannie-darwin-arm64 \
  --title "v0.1.0" \
  --notes "Initial release"
```

### Installation URL

Users will install via:
```bash
curl -sSL https://raw.githubusercontent.com/your-org/jeannie-cli/main/install.sh | bash
```

## Repository 2: jeannie-rules (Rules Repository)

### Setup

```bash
# Create new directory for rules repo
mkdir jeannie-rules
cd jeannie-rules

# Copy bundled rules structure as starting point
cp -r ../jeannie/ruleset/rules/* .

# Create README
cat > README.md << 'EOF'
# Jeannie Rules

WordPress support diagnostic rules for Jeannie.

## Usage

```bash
jeannie-cli rules pull https://github.com/your-org/jeannie-rules
```

See example rules in the folders below.
EOF

# Initialize and push
git init
git add .
git commit -m "Initial rules repository"
gh repo create jeannie-rules --public --source=. --push
```

### Directory Structure

The jeannie-rules repository should mirror the structure in `jeannie-cli/ruleset/rules`:

```
jeannie-rules/
├── README.md
├── caching/
│   ├── dropin_advanced_cache_active/
│   │   └── rule.json
│   ├── dropin_object_cache_active/
│   │   └── rule.json
│   └── dropin_db_cache_active/
│       └── rule.json
├── database/
│   ├── autoload_entries_high/
│   │   └── rule.json
│   └── orphaned_tables/
│       └── rule.json
├── plugins/
│   ├── orphaned_mu_plugins/
│   │   └── rule.json
│   └── deactivated_plugins_with_files/
│       └── rule.json
└── security/
    ├── debug_log_exposed/
    │   └── rule.json
    └── wp_config_backup_exposed/
        └── rule.json
```

**Note:** You can also just copy the `ruleset/rules` directory from jeannie-cli as a starting point.

## Configuration

### Update URLs

After creating both repositories, update these files in the `jeannie` repo:

1. **install.sh** - Update:
   - `GITHUB_REPO="your-org/jeannie-cli"`
   - `RULES_REPO="https://github.com/your-org/jeannie-rules"`

2. **internal/rules/rules.go** - Update:
   - `defaultRulesRepo = "https://github.com/your-org/jeannie-rules"`

3. **README.md** - Update all example URLs

### Environment Variable

Users can override the default rules repo:
```bash
export JEANNIE_RULES_REPO="https://github.com/custom-org/custom-rules"
```

## Workflow for Support Engineers

### Installation
```bash
# One-time installation
curl -sSL https://raw.githubusercontent.com/your-org/jeannie-cli/main/install.sh | bash

# Navigate to WordPress root
cd /var/www/wordpress

# Run checks
jeannie-cli check
```

### Output Example
```bash
$ jeannie-cli check

⚠️ advanced-cache.php present; WP still loads it even if the plugin is deactivated.
   Evidence: path=wp-content/advanced-cache.php, WP_CACHE=false
   Fix: remove/rename file; clear caches

⚠️ DB table wp_options has excessive autoloaded entries
   Evidence: DB table wp_options has 25000 autoloaded entries
   Fix: review and disable autoload for unnecessary options

✅ No orphaned mu-plugins found
```

## Adding New Rules

### In jeannie-rules repo:

1. Create rule folder: `category/rule_name/`
2. Add `rule.json`:
```json
{
  "id": "category/rule_name",
  "name": "Human Readable Name",
  "description": "Short description of the issue",
  "severity": "warning",
  "fix": "How to fix this issue",
  "check_type": "file_exists",
  "target_files": ["path/to/file.php"],
  "evidence_format": "path=${file}"
}
```
3. Commit and push
4. Users update: `jeannie-cli rules pull`

## Custom Rule Repositories

Teams can maintain their own rule repositories:

```bash
# Use custom rules
jeannie-cli rules pull https://github.com/my-team/custom-wp-rules

# Or set as default
export JEANNIE_RULES_REPO="https://github.com/my-team/custom-wp-rules"
```

This allows teams to create rules for:
- Custom plugins
- Specific hosting environments
- Internal best practices
- Client-specific checks

## Next Steps

1. Create both repositories on GitHub
2. Build and release binaries
3. Test installation script
4. Add more rules based on common support issues
5. Document rule creation process
6. Share with your support team!
