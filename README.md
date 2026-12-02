# gostow

## Repository location

`gostow init` creates `~/dotfiles` by default. To change the default, set
`repo_dir` in `$XDG_CONFIG_HOME/gostow/config.yaml` (normally
`~/.config/gostow/config.yaml`):

```yaml
repo_dir: ~/projects/dotfiles
```

Use `--config /path/to/config.yaml` to load a different file. Use
`gostow init --location /path/to/dotfiles` to override the location for one
run without changing the config. Absolute repository paths are used as-is;
relative paths and paths starting with `~/` are resolved from your home
directory.

After `gostow init`, use `gostow add ~/.zshrc` to copy a file or
`gostow add ~/.config/nvim` to copy a directory recursively into the
same repository. Symlinks inside a directory are copied as links.
`add` uses the same `--config` and `--location` options and won't
overwrite an existing file or directory.

`add` removes one leading dot from the name of the file or directory you
pass in: `~/.zshrc` is stored as `zshrc`. Names inside copied directories
are unchanged.

Use `gostow remove zshrc` to delete the stored copy. Pass the repository
entry name, not the original path. Removing a directory deletes its
contents from the repository too.
