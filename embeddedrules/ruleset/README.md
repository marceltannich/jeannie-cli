# Jeannie Default Ruleset

This directory contains the default ruleset that is **embedded directly into the Jeannie binary**.

## Structure

```
ruleset/
├── caching/
│   ├── dropin_advanced_cache_active/
│   │   └── rule.json
│   ├── dropin_object_cache_active/
│   │   └── rule.json
│   └── caching_plugin_active/
│       └── rule.json
├── database/
│   └── autoload_entries_high/
│       └── rule.json
├── plugins/
│   └── mu_plugins_present/
│       └── rule.json
└── security/
    └── debug_log_exposed/
        └── rule.json
```

## How Rules Work

**Default Rules (Embedded)**
- These rules are embedded directly in the Jeannie binary during compilation
- They are **always available** and work immediately without any setup
- No internet connection or `rules pull` command is needed

**Custom Rules (Optional)**
- You can optionally add custom rules to `~/.jeannie/rules`
- Custom rules will be merged with embedded rules
- If a custom rule has the same ID as an embedded rule, the custom rule takes precedence

## Using Custom Rules (Optional)

To create your own rules repository, copy this structure to a new repo and customize as needed.

```bash
# Pull rules from your custom repository (feature coming soon)
jeannie-cli rules pull https://github.com/your-org/custom-wp-rules
```

Note: The `rules pull` command is optional and only needed if you want to add custom rules beyond the embedded defaults.
