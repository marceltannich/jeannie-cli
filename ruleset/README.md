# Jeannie Default Ruleset

This directory contains example rules that serve as the default ruleset for the jeannie-rules repository.

## Structure

```
ruleset/
├── caching/
│   ├── dropin_advanced_cache_active/
│   │   └── rule.json
│   └── dropin_object_cache_active/
│       └── rule.json
├── database/
│   └── autoload_entries_high/
│       └── rule.json
├── plugins/
│   └── orphaned_mu_plugins/
│       └── rule.json
└── security/
    └── debug_log_exposed/
        └── rule.json
```

## How Rules Work

On installation, Jeannie pulls rules from the default repository to `~/.jeannie/rules`.

To create your own rules repository, copy this structure to a new repo and customize as needed.

## Using Custom Rules

```bash
# Pull default rules (done automatically on install)
jeannie-cli rules pull

# Pull rules from your custom repository
jeannie-cli rules pull https://github.com/your-org/custom-wp-rules
```

The `rules pull` command replaces all existing rules with the new set.
