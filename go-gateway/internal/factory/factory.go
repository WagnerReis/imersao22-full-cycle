package factory

import (
	"database/sql"

	"github.com/devfullcycle/imersao22/go-gateway/internal/repository"
	"github.com/devfullcycle/imersao22/go-gateway/internal/service"
)

func NewAccountService(db *sql.DB) *service.AccountService {
	accountRepository := repository.NewAccountRepository(db)
	return service.NewAccountService(accountRepository)
}

func NewInvoiceService(db *sql.DB, accountService *service.AccountService) *service.InvoiceService {
	invoiceRepository := repository.NewInvoiceRepository(db)
	return service.NewInvoiceService(invoiceRepository, *accountService)
}
