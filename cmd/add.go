/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:   "add <path>",
	Short: "Copy a file or directory into the dotfile repository",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		repo, err := repoDir(cmd)
		if err != nil {
			return err
		}
		if err := copyIntoRepo(args[0], repo); err != nil {
			return fmt.Errorf("add %q: %w", args[0], err)
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Added %s to dotfiles repository at %s\n", args[0], repo)
		return nil
	},
}

func copyIntoRepo(src, repo string) error {
	if src == "" {
		return errors.New("source path must not be empty")
	}
	src, err := filepath.Abs(src)
	if err != nil {
		return err
	}
	name := strings.TrimPrefix(filepath.Base(src), ".")
	if !filepath.IsLocal(name) {
		return fmt.Errorf("cannot use %q as a repository entry name", name)
	}
	dstRoot := filepath.Join(repo, name)

	return filepath.WalkDir(src, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		dst := filepath.Join(dstRoot, rel)

		if d.IsDir() {
			if rel == "." {
				if err := checkRepoOutsideSource(repo, d); err != nil {
					return err
				}
			}
			// WalkDir visits parents before their children. Mkdir also
			// refuses to merge the source into an existing directory.
			return os.Mkdir(dst, 0o700)
		}
		if d.Type()&os.ModeSymlink != 0 {
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			return os.Symlink(target, dst)
		}

		info, err := d.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("cannot copy %q: not a regular file or symlink", path)
		}
		return copyFile(path, dst, info.Mode().Perm())
	})
}

func checkRepoOutsideSource(repo string, source fs.DirEntry) error {
	info, err := source.Info()
	if err != nil {
		return err
	}
	dir, err := filepath.EvalSymlinks(repo)
	if err != nil {
		return err
	}

	// Compare directory identities to catch aliases and case differences
	// before WalkDir can discover the destination it would be creating.
	for {
		ancestor, err := os.Stat(dir)
		if err != nil {
			return err
		}
		if os.SameFile(info, ancestor) {
			return fmt.Errorf("repository %q is inside the source directory or is the source itself", repo)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil
		}
		dir = parent
	}
}

func copyFile(src, dst string, mode fs.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}

	_, copyErr := io.Copy(out, in)
	if err := errors.Join(copyErr, out.Close()); err != nil {
		return errors.Join(err, os.Remove(dst))
	}
	return nil
}

func init() {
	rootCmd.AddCommand(addCmd)
}
