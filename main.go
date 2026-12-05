// Package main is the vstodo CLI entry point.
package main

import (
	"fmt"
	"os"

	"vstodo/internal/app"
)

var Version = "dev"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(2)
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	if cmd == "-v" || cmd == "--version" || cmd == "-version" || cmd == "version" {
		fmt.Printf("vstodo version %s\n", Version)
		return
	}

	if cmd == "--update" || cmd == "update" {
		if err := cmdUpdate(args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// Help is a global CLI operation and must work outside a repository.
	if cmd == "-h" || cmd == "--help" || cmd == "help" {
		printCommandHelp(args)
		return
	}
	for _, arg := range args {
		if arg == "-h" || arg == "--help" {
			printCommandHelp([]string{cmd})
			return
		}
	}

	if cmd == "demo" {
		if err := cmdDemo(args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if cmd == "init" {
		if err := cmdInit(args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if cmd == "adopt" {
		if err := cmdAdopt(args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if cmd == "clone" {
		if err := cmdClone(args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
		return
	}

	a, err := app.New(".")
	if err != nil {
		fmt.Fprintf(os.Stderr, "vstodo: not a vstodo repository (or any parent directory): .vstodo\n")
		os.Exit(1)
	}

	switch cmd {
	case "clone":
		if err := cmdClone(args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "init":
		if err := cmdInit(args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "add":
		if err := cmdAdd(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "commit":
		if err := cmdCommit(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "status":
		if err := cmdStatus(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "log":
		if err := cmdLog(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "cat-file":
		if err := cmdCatFile(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "hash-object":
		if err := cmdHashObject(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "branch":
		if err := cmdBranch(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "checkout":
		if err := cmdCheckout(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "diff":
		if err := cmdDiff(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "show":
		if err := cmdShow(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "merge":
		if err := cmdMerge(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "merge-base":
		if err := cmdMergeBase(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "tag":
		if err := cmdTag(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "reset":
		if err := cmdReset(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "rm":
		if err := cmdRm(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "rebase":
		if err := cmdRebase(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "blame":
		if err := cmdBlame(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "bisect":
		if err := cmdBisect(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "stash":
		if err := cmdStash(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "cherry-pick":
		if err := cmdCherryPick(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "notes":
		if err := cmdNotes(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "config":
		if err := cmdConfig(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "gc":
		if err := cmdGC(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "fsck":
		if err := cmdFSCK(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}

	case "worktree":
		if err := cmdWorktree(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "bundle":
		if err := cmdBundle(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "remote":
		if err := cmdRemote(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "ls-remote":
		if err := cmdLSRemote(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "fetch":
		if err := cmdFetch(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "git-status":
		if err := cmdGitStatus(args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "sync-git":
		if err := cmdSyncGit(args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "export-git":
		if err := cmdExportGit(args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "push":
		if err := cmdPush(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}
	case "pull":
		if err := cmdPull(a, args); err != nil {
			fmt.Fprintf(os.Stderr, "vstodo: %v\n", err)
			os.Exit(1)
		}

	default:
		fmt.Fprintf(os.Stderr, "vstodo: '%s' is not a vstodo command. See 'vstodo help'.\n", cmd)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`vstodo - an independent version-control system with Git-compatible interoperability

Usage: vstodo <command> [options] [args]

Global commands:
  --help, help [command]  Show general or command-specific help
  --version               Show the installed version
  --update [--check]      Check for and install a verified update

Core commands:
  demo         Create a sample repository demonstrating VSTodo features
  clone        Clone a repository into a new directory
  init         Initialize a new vstodo repository
  adopt        Add VSTodo to an existing Git repository without replacing .git
  git-status   Compare Git and VSTodo branch tips after adoption
  sync-git     Import Git-side commits by fast-forward without changing Git
  export-git   Export VSTodo commits into the adopted Git branch
  config       Get and set repository configuration
  add          Add file contents to the staging index
  commit       Record changes to the repository
  status       Show the working tree status
  log          Show commit history
  branch       List, create, or delete branches
  checkout     Switch branches or restore files
  diff         Show changes between commits, the index, or the working tree
  show         Show a commit, tag, or tree
  merge        Merge changes from another branch into the current branch
  tag          Create, list, or delete tags
  reset        Reset current HEAD to the specified state
  rm           Remove files from the working tree and the index
  rebase       Reapply commits on top of another base tip

Advanced commands:
  blame        Show what revision and author last modified each line
  bisect       Find by binary search the change that introduced a bug
  stash        Stash changes in a dirty working tree away
  cherry-pick  Apply the changes introduced by some existing commits
  notes        Add or inspect object notes
  gc           Cleanup unnecessary files and optimize the repository
  fsck         Verify repository objects and references
  worktree     Manage multiple working trees
  bundle       Move objects and refs by archive
  remote       Manage named HTTP remotes
  ls-remote    List references advertised by a remote
  fetch        Download remote objects and update tracking refs
  push         Publish a branch to an HTTP remote (fast-forward only)
  pull         Fetch a remote branch and merge it into the current branch

Plumbing:
  hash-object   Compute the object ID for a file
  cat-file      Provide the content or type of repository objects
  merge-base    Find the best common ancestor of two commits

Run 'vstodo help <command>' for command-specific help.`)
}

func printCommandHelp(args []string) {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		printUsage()
		return
	}

	help := map[string]string{
		"update":      "Usage: vstodo --update [--check]\nCheck GitHub Releases and install a Sigstore-verified update with SHA-256 asset validation.\n",
		"init":        "Usage: vstodo init [path]\nInitialize a new VSTodo repository.\n",
		"clone":       "Usage: vstodo clone <url> [directory]\nClone a remote VSTodo repository.\n",
		"adopt":       "Usage: vstodo adopt [path]\nAdopt an existing Git repository without replacing .git.\n",
		"demo":        "Usage: vstodo demo [path]\nCreate a demonstration repository.\n",
		"add":         "Usage: vstodo add <file> [file...]\nStage file contents.\n",
		"commit":      "Usage: vstodo commit -m <message>\nCreate a commit from the staging index.\n",
		"status":      "Usage: vstodo status\nShow staged, unstaged, deleted, and untracked changes.\n",
		"log":         "Usage: vstodo log [-n <count>]\nShow commit history.\n",
		"branch":      "Usage: vstodo branch [name] | vstodo branch -d <name>\nList, create, or delete branches.\n",
		"checkout":    "Usage: vstodo checkout <branch-or-commit>\nSwitch branches or check out a commit.\n",
		"diff":        "Usage: vstodo diff [commit1 commit2]\nShow changes between the index, working tree, or commits.\n",
		"show":        "Usage: vstodo show <object>\nShow a commit, tag, tree, or blob.\n",
		"merge":       "Usage: vstodo merge <branch>\nMerge a branch into the current branch.\n",
		"merge-base":  "Usage: vstodo merge-base <commit> <commit>\nFind and print the best common ancestor of two commits.\n",
		"tag":         "Usage: vstodo tag [name] | vstodo tag -d <name>\nList, create, or delete tags.\n",
		"reset":       "Usage: vstodo reset [--hard] <commit>\nMove the current branch or HEAD to a commit.\n",
		"rm":          "Usage: vstodo rm <file> [file...]\nRemove files from the working tree and index.\n",
		"rebase":      "Usage: vstodo rebase <branch>\nReapply commits on top of another branch.\n",
		"blame":       "Usage: vstodo blame <file>\nShow the commit that last changed each line.\n",
		"bisect":      "Usage: vstodo bisect start|good|bad|reset [commit]\nFind the commit that introduced a regression.\n",
		"stash":       "Usage: vstodo stash [list|apply|pop]\nSave and restore working-tree changes.\n",
		"cherry-pick": "Usage: vstodo cherry-pick <commit>\nApply the changes from an existing commit.\n",
		"notes":       "Usage: vstodo notes add|show <object> [message]\nAdd or inspect object notes.\n",
		"gc":          "Usage: vstodo gc [--dry-run|--prune]\nReport or prune unreachable loose objects.\n",
		"fsck":        "Usage: vstodo fsck\nVerify repository objects and references without modifying them.\n",
		"worktree":    "Usage: vstodo worktree add|list|remove [args]\nManage linked working trees.\n",
		"bundle":      "Usage: vstodo bundle create|unbundle [args]\nMove repository objects and refs by archive.\n",
		"remote":      "Usage: vstodo remote add|remove|get-url [-v]\nManage named HTTP remotes.\n",
		"ls-remote":   "Usage: vstodo ls-remote <remote-or-url>\nList references advertised by a remote.\n",
		"fetch":       "Usage: vstodo fetch [remote]\nDownload remote objects and update tracking refs.\n",
		"push":        "Usage: vstodo push [remote] [branch]\nPublish a branch to an HTTP remote.\n",
		"pull":        "Usage: vstodo pull [remote] [branch]\nFetch and integrate a remote branch.\n",
		"git-status":  "Usage: vstodo git-status\nCompare Git and VSTodo branch tips after adoption.\n",
		"sync-git":    "Usage: vstodo sync-git [branch]\nImport Git-side commits by fast-forward.\n",
		"export-git":  "Usage: vstodo export-git [branch]\nExport VSTodo commits into the adopted Git branch.\n",
		"hash-object": "Usage: vstodo hash-object <file>\nCompute a blob object ID.\n",
		"cat-file":    "Usage: vstodo cat-file -t|-p <object>\nInspect a repository object.\n",
	}
	if text, ok := help[args[0]]; ok {
		fmt.Print(text)
		fmt.Println("Run 'vstodo help' for the full command list.")
		return
	}
	fmt.Fprintf(os.Stderr, "vstodo: unknown help topic %q\n", args[0])
	printUsage()
}
