package model

import (
	"context"
	"fmt"
	"os/exec"
	"path"
	"strings"
	"time"

	"github.com/antvirf/stui/internal/config"
	"github.com/antvirf/stui/internal/logger"
)

func getScontrolDataWithTimeout(command string, columns *[]config.ColumnConfig, timeout time.Duration, computeColumnWidths bool, parserFunction func(string, *parsePlan) [][]string) (*TableData, error) {
	startTime := time.Now()
	FetchCounter.increment()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	fullCommand := path.Join(config.SlurmBinariesPath, "scontrol") + " " + command
	cmd := execStringCommand(ctx, fullCommand)
	rawOut, err := cmd.CombinedOutput()
	out := string(rawOut)
	execTime := time.Since(startTime).Milliseconds()

	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			logger.Debugf("scontrol: timed out after %dms: %s", execTime, fullCommand)
			return EmptyTableData(), fmt.Errorf("timeout after %v", timeout)
		}
		logger.Debugf("scontrol: failed after %dms: %s (%v)", execTime, fullCommand, err)
		return EmptyTableData(), fmt.Errorf("%v", err)
	}

	logger.Debugf("scontrol: completed in %dms: %s", execTime, fullCommand)

	plan := newParsePlan(columns)
	rawRows := parserFunction(out, plan)
	return buildTableDataFromRawRows(rawRows, plan, columns, computeColumnWidths), nil
}

func GetNodeDetailsWithTimeout(nodeName string, timeout time.Duration) (string, error) {
	startTime := time.Now()
	FetchCounter.increment()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	fullCommand := fmt.Sprintf("%s show node %s", path.Join(config.SlurmBinariesPath, "scontrol"), nodeName)
	cmd := execStringCommand(ctx, fullCommand)
	out, err := cmd.Output()
	execTime := time.Since(startTime).Milliseconds()

	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			logger.Debugf("scontrol: timed out after %dms: %s", execTime, fullCommand)
			return "", fmt.Errorf("timeout after %v", timeout)
		}
		logger.Debugf("scontrol: failed after %dms: %s (%v)", execTime, fullCommand, err)
		return "", fmt.Errorf("scontrol failed: %v", err)
	}

	logger.Debugf("scontrol: completed in %dms: %s", execTime, fullCommand)
	return string(out), nil
}

func GetJobDetailsWithTimeout(jobID string, timeout time.Duration) (string, error) {
	startTime := time.Now()
	FetchCounter.increment()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	fullCommand := fmt.Sprintf("%s show job %s", path.Join(config.SlurmBinariesPath, "scontrol"), jobID)
	cmd := execStringCommand(ctx, fullCommand)
	out, err := cmd.Output()
	execTime := time.Since(startTime).Milliseconds()

	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			logger.Debugf("scontrol: timed out after %dms: %s", execTime, fullCommand)
			return "", fmt.Errorf("timeout after %v", timeout)
		}
		logger.Debugf("scontrol: failed after %dms: %s (%v)", execTime, fullCommand, err)
		return "", fmt.Errorf("scontrol failed: %v", err)
	}

	logger.Debugf("scontrol: completed in %dms: %s", execTime, fullCommand)
	return string(out), nil
}

func getSdiagWithTimeout(timeout time.Duration) (string, error) {
	startTime := time.Now()
	FetchCounter.increment()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	fullCommand := path.Join(config.SlurmBinariesPath, "sdiag")
	cmd := execStringCommand(ctx, fullCommand)
	out, err := cmd.Output()
	execTime := time.Since(startTime).Milliseconds()

	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			logger.Debugf("sdiag: timed out after %dms: %s", execTime, fullCommand)
			return "", fmt.Errorf("timeout after %dms", timeout)
		}
		logger.Debugf("sdiag: failed after %dms: %s (%v)", execTime, fullCommand, err)
		return "", fmt.Errorf("sdiag failed: %v", err)
	}

	logger.Debugf("sdiag: completed in %dms: %s", execTime, fullCommand)
	return string(out), nil
}

func getAssocLimitsWithTimeout(timeout time.Duration) (string, error) {
	startTime := time.Now()
	FetchCounter.increment()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	fullCommand := path.Join(config.SlurmBinariesPath, "scontrol") + " show assoc_mgr"
	cmd := execStringCommand(ctx, fullCommand)
	out, err := cmd.Output()
	execTime := time.Since(startTime).Milliseconds()

	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			logger.Debugf("scontrol show assoc_mgr: timed out after %dms: %s", execTime, fullCommand)
			return "", fmt.Errorf("timeout after %v", timeout)
		}
		logger.Debugf("scontrol show assoc_mgr: failed after %dms: %s (%v)", execTime, fullCommand, err)
		return "", fmt.Errorf("scontrol show assoc_mgr failed: %v", err)
	}

	logger.Debugf("scontrol show assoc_mgr: completed in %dms: %s", execTime, fullCommand)
	return string(out), nil
}

func execStringCommand(ctx context.Context, cmd string) *exec.Cmd {
	return exec.CommandContext(ctx, strings.Split(cmd, " ")[0], strings.Split(cmd, " ")[1:]...)
}
