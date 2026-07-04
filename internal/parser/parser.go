package parser

import (
	"errors"
	"strconv"
	"strings"

	"github.com/SybbotaS/concurrent-log-analyzer/internal/models"
)

var (
	ErrInvalidFormat = errors.New("invalid log format")
	ErrInvalidStatus = errors.New("invalid status code")
)

func ParseLine(line string) (models.LogEntry, error) {
	prefix, rest, found := strings.Cut(line, "\"")
	if !found {
		return models.LogEntry{}, ErrInvalidFormat
	}

	requestPart, suffix, found := strings.Cut(rest, "\"")
	if !found {
		return models.LogEntry{}, ErrInvalidFormat
	}

	ipFields := strings.Fields(prefix)
	if len(ipFields) < 1 {
		return models.LogEntry{}, ErrInvalidFormat
	}

	reqFields := strings.Fields(requestPart)
	if len(reqFields) != 3 {
		return models.LogEntry{}, ErrInvalidFormat
	}

	statusFields := strings.Fields(suffix)
	if len(statusFields) < 1 {
		return models.LogEntry{}, ErrInvalidFormat
	}

	status, err := strconv.Atoi(statusFields[0])
	if err != nil {
		return models.LogEntry{}, ErrInvalidStatus
	}

	return models.LogEntry{
		IP:     ipFields[0],
		Method: reqFields[0],
		Path:   reqFields[1],
		Status: status,
	}, nil
}
