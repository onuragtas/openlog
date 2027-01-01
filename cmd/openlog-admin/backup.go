package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/app"
	"github.com/onuragtas/openlog/internal/backup"
	"github.com/onuragtas/openlog/internal/config"
	"github.com/onuragtas/openlog/internal/serversettings"
)

// backupFileCommand runs the commands that need no installation: they are also used on an empty server, before there is a .env, and on the
// computer of whoever keeps the key. handled is false for the others.
func backupFileCommand(args []string, stdin io.Reader, stdout io.Writer) (handled bool, err error) {
	if len(args) < 2 || args[0] != "backup" {
		return false, nil
	}
	switch args[1] {
	case "keygen":
		private, public, err := backup.NewKey()
		if err != nil {
			return true, err
		}
		_, err = io.WriteString(stdout, backup.KeyFile(private, public, time.Now()))
		return true, err
	case "decrypt":
		fs := flag.NewFlagSet("backup decrypt", flag.ContinueOnError)
		keyFile := fs.String("key", "", "file with the private key")
		if err := fs.Parse(args[2:]); err != nil {
			return true, err
		}
		if *keyFile == "" || fs.NArg() > 0 {
			return true, errors.New("usage: openlog-admin backup decrypt --key FILE < FILE.age > FILE")
		}
		key, err := os.Open(*keyFile)
		if err != nil {
			return true, err
		}
		defer key.Close()
		return true, backup.Decrypt(key, stdin, stdout)
	}
	return false, nil
}

// backupCommand sets the public key of the backups, as Settings -> Server does. install-server.sh uses it.
func backupCommand(ctx context.Context, cfg config.Config, args []string, stdout io.Writer) error {
	if len(args) != 2 || args[0] != "encrypt-for" {
		return errors.New("usage: openlog-admin backup keygen | decrypt --key FILE | encrypt-for PUBLIC-KEY[,PUBLIC-KEY]")
	}
	if len(cfg.Server.Backup.Recipients) > 0 {
		return errors.New("OPENLOG_BACKUP_RECIPIENTS is set in the environment; change it there")
	}
	keys := config.SplitBackupRecipients(args[1])
	if len(keys) == 0 {
		return errors.New("no public key given")
	}
	if err := config.ValidateBackupRecipients(keys); err != nil {
		return fmt.Errorf("the public key: %w", err)
	}
	pool, err := app.OpenPostgres(ctx, cfg, "openlog-admin")
	if err != nil {
		return err
	}
	defer pool.Close()
	_, err = serversettings.PGStore{Pool: pool}.Update(ctx, serversettings.Actor{Email: "openlog-admin"}, func(s *serversettings.Stored) (map[string]any, error) {
		s.BackupRecipients = keys
		return map[string]any{"backup_recipients": keys}, nil
	})
	if err == nil {
		fmt.Fprintf(stdout, "backups are encrypted for %s from the next one on\n", strings.Join(keys, ", "))
	}
	return err
}
