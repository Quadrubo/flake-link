package linker

import (
	"fmt"
	"os"
	"path/filepath"

	"flake-link/internal/config"
	"flake-link/internal/util"
)

func Link(cfg *config.Config, projectName string) error {
	project, err := findProject(cfg, projectName)
	if err != nil {
		return fmt.Errorf("linker: failed to find project %s: %w", projectName, err)
	}

	sourceDir := util.ExpandPath(filepath.Join(cfg.Sources[project.Source].Path, project.Name))
	targetDir := util.ExpandPath(filepath.Join(project.Path, project.Name))

	for _, file := range project.Files {
		src := filepath.Join(sourceDir, file)
		dst := filepath.Join(targetDir, file)

		// Overwrite existing files or symlink if present
		if fi, err := os.Lstat(dst); err == nil && fi.Mode()&os.ModeSymlink != 0 {
			err := os.Remove(dst)
			if err != nil {
				return fmt.Errorf("linker: failed to remove existing file or symlink %s: %w", dst, err)
			}
		}

		if err := os.Symlink(src, dst); err != nil {
			return fmt.Errorf("linker: failed to link %s to %s: %w", src, dst, err)
		}

		fmt.Printf("Linked %s to %s\n", src, dst)
	}

	return nil
}

func Unlink(cfg *config.Config, projectName string) error {
	project, err := findProject(cfg, projectName)
	if err != nil {
		return fmt.Errorf("linker: failed to find project %s: %w", projectName, err)
	}

	targetDir := util.ExpandPath(filepath.Join(project.Path, project.Name))

	for _, file := range project.Files {
		dst := filepath.Join(targetDir, file)

		fi, err := os.Lstat(dst)
		if err != nil {
			if os.IsNotExist(err) {
				fmt.Printf("%s does not exist, skipping\n", dst)
			} else {
				return fmt.Errorf("linker: failed to stat %s: %w", dst, err)
			}
		} else {
			if fi.Mode()&os.ModeSymlink != 0 {
				if err := os.Remove(dst); err != nil {
					return fmt.Errorf("linker: failed to unlink symlink %s: %w", dst, err)
				}

				fmt.Printf("Unlinked symlink %s\n", dst)
			} else {
				return fmt.Errorf("%s exists but is not a symlink, skipping", dst)
			}
		}
	}

	return nil
}

func Status(cfg *config.Config) error {
	for _, project := range cfg.Projects {
		targetDir := util.ExpandPath(filepath.Join(project.Path, project.Name))

		for _, file := range project.Files {
			dst := filepath.Join(targetDir, file)
			fi, err := os.Lstat(dst)
			if err != nil {
				if os.IsNotExist(err) {
					fmt.Printf("%s/%s/%s: ❌ missing\n", project.Source, project.Name, file)
					continue
				} else {
					fmt.Printf("%s/%s/%s: ❌ failed to stat: %v\n", project.Source, project.Name, file, err)
					continue
				}
			}

			if fi.Mode()&os.ModeSymlink == 0 {
				fmt.Printf("%s/%s/%s: ❌ not a symlink\n", project.Source, project.Name, file)
				continue
			}

			fmt.Printf("%s/%s/%s: ✅ linked\n", project.Source, project.Name, file)
		}
	}

	return nil
}

func findProject(cfg *config.Config, name string) (*config.Project, error) {
	for _, project := range cfg.Projects {
		if project.Name == name {
			return &project, nil
		}
	}
	return nil, fmt.Errorf("linker: project %q not found in config", name)
}
