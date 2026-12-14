# goblade-filters

Add pipe filters to goblade’s escaped Blade echoes. Chain built-in filters, registered functions and Laravel-style string methods in standalone Go or Laravel for Go.

Community package, not affiliated with Laravel.

```blade
<h1>{{ ' this is a title ' | trim | title }}</h1>
```

This package ports [conedevelopment/blade-filters](https://github.com/conedevelopment/blade-filters) for [goblade](https://github.com/bowerbird-si/goblade). The Go suite checks all 546 PHP-generated cases.

| If you want to… | Read |
| --- | --- |
| Render your first filtered string | [Getting started](getting-started.md) |
| Use a filter or register one | [Pipe filters](filters.md) |
| Install filters across your application’s views | [Laravel for Go](laravel.md) |
| Format prices, dates and labels | [Cookbook](cookbook.md) |
| Port a PHP Blade template | [Migrating from PHP](migrating-from-php.md) |
| Diagnose syntax or render failures | [Troubleshooting](troubleshooting.md) |
| Review escaping and resource limits | [Security](security.md) |
