package payments

import (
	"connectrpc.com/connect"
	paymentsv1 "github.com/kunalPisolkar24/detectAI/services/users/proto/users/payments"
)

type (
	Request[T any]                            = connect.Request[T]
	Response[T any]                           = connect.Response[T]
	BillingAddress                            = paymentsv1.BillingAddress
	CancelSubscriptionRequest                 = paymentsv1.CancelSubscriptionRequest
	CancelSubscriptionResponse                = paymentsv1.CancelSubscriptionResponse
	GetSubscriptionRequest                    = paymentsv1.GetSubscriptionRequest
	GetSubscriptionResponse                   = paymentsv1.GetSubscriptionResponse
	GetUpdatePaymentMethodTransactionRequest  = paymentsv1.GetUpdatePaymentMethodTransactionRequest
	GetUpdatePaymentMethodTransactionResponse = paymentsv1.GetUpdatePaymentMethodTransactionResponse
	GetTransactionInvoiceURLRequest           = paymentsv1.GetTransactionInvoiceURLRequest
	GetTransactionInvoiceURLResponse          = paymentsv1.GetTransactionInvoiceURLResponse
	IngestEventRequest                        = paymentsv1.IngestEventRequest
	IngestEventResponse                       = paymentsv1.IngestEventResponse
	ListPaymentMethodsRequest                 = paymentsv1.ListPaymentMethodsRequest
	ListPaymentMethodsResponse                = paymentsv1.ListPaymentMethodsResponse
	ListTransactionsRequest                   = paymentsv1.ListTransactionsRequest
	ListTransactionsResponse                  = paymentsv1.ListTransactionsResponse
	OnResume                                  = paymentsv1.OnResume
	PauseSubscriptionRequest                  = paymentsv1.PauseSubscriptionRequest
	PauseSubscriptionResponse                 = paymentsv1.PauseSubscriptionResponse
	PaymentCleanupRequest                     = paymentsv1.PaymentCleanupRequest
	PaymentCleanupResponse                    = paymentsv1.PaymentCleanupResponse
	PaymentMethod                             = paymentsv1.PaymentMethod
	PaymentSweepRequest                       = paymentsv1.PaymentSweepRequest
	PaymentSweepResponse                      = paymentsv1.PaymentSweepResponse
	PaymentTransaction                        = paymentsv1.PaymentTransaction
	ProcessBatchRequest                       = paymentsv1.ProcessBatchRequest
	ProcessBatchResponse                      = paymentsv1.ProcessBatchResponse
	RemoveScheduledChangeRequest              = paymentsv1.RemoveScheduledChangeRequest
	RemoveScheduledChangeResponse             = paymentsv1.RemoveScheduledChangeResponse
	ResumeSubscriptionRequest                 = paymentsv1.ResumeSubscriptionRequest
	ResumeSubscriptionResponse                = paymentsv1.ResumeSubscriptionResponse
	Subscription                              = paymentsv1.Subscription
	SubscriptionEffectiveFrom                 = paymentsv1.SubscriptionEffectiveFrom
	ResumeSubscriptionRequest_Immediately     = paymentsv1.ResumeSubscriptionRequest_Immediately
	ResumeSubscriptionRequest_At              = paymentsv1.ResumeSubscriptionRequest_At
	UpdatePaymentAddressRequest               = paymentsv1.UpdatePaymentAddressRequest
	UpdatePaymentAddressResponse              = paymentsv1.UpdatePaymentAddressResponse
)
