# Jeannie Rules Repository

Example structure for `jeannie-rules` repository that can be hosted separately.

## Quick Start

```bash
# Install jeannie
curl -sSL https://raw.githubusercontent.com/marceltannich/jeannie-cli/main/install.sh | bash

# Pull rules (automatic if using install script)
jeannie-cli rules pull https://github.com/marceltannich/jeannie-rules

# Run checks from WordPress root
cd /path/to/wordpress
jeannie-cli check
```

## Repository Structure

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

## Rule Format

Each rule is in its own folder with a `rule.json` file:

### File Existence Check
```json
{
  "id": "caching/dropin_advanced_cache_active",
  "name": "Advanced Cache Drop-in Active",
  "description": "advanced-cache.php present; WP still loads it even if the plugin is deactivated.",
  "severity": "warning",
  "fix": "remove/rename file; clear caches",
  "check_type": "file_exists_with_config",
  "target_files": ["wp-content/advanced-cache.php"],
  "config_checks": [
    {
      "file": "wp-config.php",
      "pattern": "WP_CACHE",
      "match_means": "issue"
    }
  ],
  "evidence_format": "path=${file}, WP_CACHE=${wp_cache_value}"
}
```

### Database Query Check
```json
{
  "id": "database/autoload_entries_high",
  "name": "High Autoload Entries",
  "description": "DB table wp_options has excessive autoloaded entries",
  "severity": "warning",
  "fix": "review and disable autoload for unnecessary options",
  "check_type": "db_query",
  "query": "SELECT COUNT(*) as count FROM wp_options WHERE autoload = 'yes'",
  "threshold": {
    "operator": ">",
    "value": 1000
  },
  "evidence_format": "DB table wp_options has ${count} autoloaded entries"
}
```

## Check Types

### `file_exists`
Checks if a file exists (issue if found).
- `target_files`: Array of file paths relative to WP root

### `file_exists_with_config`
Checks file existence combined with config file validation.
- `target_files`: Array of file paths
- `config_checks`: Additional checks in wp-config.php or other files

### `db_query`
Executes a database query and checks against threshold.
- `query`: SQL query to execute
- `threshold`: Comparison operator and value

### `directory_scan`
Scans a directory for orphaned or problematic files.
- `target_directory`: Directory to scan
- `orphan_detection`: Configuration for detecting unused files

## Severity Levels

- `critical`: Security issues, data loss risks
- `warning`: Performance issues, configuration problems
- `info`: Informational findings, best practices

## Creating Custom Rules

1. Create a new folder: `category/rule_name/`
2. Add `rule.json` with the rule definition
3. Test locally: `jeannie-cli check`
4. Commit and push to your rules repository
5. Users update with: `jeannie-cli rules pull`

## Example Output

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

## Contributing

We welcome custom rules! Please submit PRs with:
- Clear rule description
- Evidence format for debugging
- Actionable fix instructions
- Test cases

## License

MIT
