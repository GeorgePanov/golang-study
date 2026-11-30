package main

import "fmt"

func dz13() {
	// task1()
	// task2()
	// task3()
	// task4()
	task5()
}

// Task1
type Notifier interface {
	Send() string
	ChannelName() string
}

type EmailNotification struct {
	Email string
	Topic string
}

func (e EmailNotification) Send() string {
	return fmt.Sprintf("Email отправлен на %q по теме %q", e.Email, e.Topic)
}

func (e EmailNotification) ChannelName() string {
	return "Email"
}

type PushNotification struct {
	DeviceID string
	Message  string
}

func (p PushNotification) Send() string {
	return fmt.Sprintf("Push отправлен на устройство %q по теме %q", p.DeviceID, p.Message)
}

func (e PushNotification) ChannelName() string {
	return "Push"
}

func task1() {
	email := EmailNotification{
		Email: "test@goflix.com",
		Topic: "Новая подборка для вас",
	}
	push := PushNotification{
		DeviceID: "Device64",
		Message:  "Вышел новый эпизод",
	}
	items := []Notifier{email, push}

	for _, item := range items {
		fmt.Println("Канал:", item.ChannelName())
		fmt.Println("Результат:", item.Send())
	}
}

// Task2
type Exporter interface {
	Export() string
}

type CSVExport struct {
	fileName string
}

func (c CSVExport) Export() string {
	return "CSV_EXPORT: " + c.fileName
}

type JSONExport struct {
	fileName string
}

func (c JSONExport) Export() string {
	return "JSON_EXPORT: " + c.fileName
}

func RunExport(e Exporter) {
	fmt.Println(e.Export())
}

func task2() {
	csv := CSVExport{
		fileName: "watch_stats.csv",
	}
	json := JSONExport{
		fileName: "watch_stats.json",
	}

	RunExport(csv)
	RunExport(json)
}

// Task3
type Authorizer interface {
	Authorize() string
}

type Capturer interface {
	Capture() string
}

type PaymentProvider interface {
	Authorizer
	Capturer
}

type StructProvider struct {
	Merchant string
}

func (s StructProvider) Authorize() string {
	return "Платёж авторизован для мерчанта " + s.Merchant
}

func (s StructProvider) Capture() string {
	return "Списание подтверждено для мерчанта " + s.Merchant
}

func (s StructProvider) String() string {
	return "Провайдер Stripe для " + s.Merchant
}

func task3() {
	provider := StructProvider{Merchant: "GoFlix EU"}

	var paymentProvider PaymentProvider = provider

	fmt.Println(paymentProvider.Authorize())
	fmt.Println(paymentProvider.Capture())
	fmt.Println(provider)
}

// Task4
type SeriesResult struct {
	Title string
}

func InspectSearchResult(value any) {
	switch v := value.(type) {
	case string:
		fmt.Println("-- string --", v)
	case int:
		fmt.Println("-- int --", v)
	case bool:
		fmt.Println("-- bool --", v)
	case SeriesResult:
		fmt.Println("-- SeriesResult --", v.Title)
	default:
		fmt.Printf("-- Неизвестный тип -- %T\n", v)
	}
}

func task4() {
	InspectSearchResult("The Office")
	InspectSearchResult(12)
	InspectSearchResult(true)
	InspectSearchResult(SeriesResult{Title: "Severance"})
	InspectSearchResult([]string{"Drama", "Sci-Fi"})
}

// Task5
type ModerationError struct {
	ContentID string
	Reason    string
}

func (e *ModerationError) Error() string {
	return fmt.Sprintf("Контент %s отклонён: %s", e.ContentID, e.Reason)
}

func CheckPoster(status string) error {
	if status == "approved" {
		return nil
	}

	return &ModerationError{ContentID: "TestID", Reason: "TestReason"}
}

func WrongModerationNil() error {
	var err *ModerationError = nil
	return err
}

func task5() {
	okErr := CheckPoster("approved")
	fmt.Println("approved error:", okErr)

	badErr := CheckPoster("rejected")
	if badErr != nil {
		fmt.Println("rejected error:", badErr)

		if modErr, ok := badErr.(*ModerationError); ok {
			fmt.Println("ID контента:", modErr.ContentID)
			fmt.Println("Причина:", modErr.Reason)
		}
	}

	nilErr := WrongModerationNil()
	fmt.Println("nilErr == nil", nilErr == nil)
	fmt.Printf("Тип nilErr %T\n", nilErr)

}
