# Jeannie Rules Repository Structure

This document shows the expected structure for a `jeannie-rules` repository.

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

## Rule File Format

Each `rule.json` contains:

```json
{
  "id": "caching/dropin_advanced_cache_active",
  "name": "Advanced Cache Drop-in Active",
  "description": "advanced-cache.php present; WP still loads it even if the plugin is deactivated.",
  "severity": "warning",
  "fix": "remove/rename file; clear caches",
  "check_type": "file_exists",
  "patterns": ["wp-content/advanced-cache.php"],
  "additional_checks": [
    {
      "type": "config_value",
      "file": "wp-config.php",
      "constant": "WP_CACHE",
      "expected": "false"
    }
  ]
}
```

## Check Types

- `file_exists`: Check if file/folder exists
- `file_pattern`: Check file contents with regex
- `db_query`: Run database query (requires DB credentials)
- `config_value`: Check wp-config.php constants
- `file_count`: Count files in directory
- `file_size`: Check file size

## Example Rules Repository

Create this as a separate repository: `github.com/your-org/jeannie-rules`
