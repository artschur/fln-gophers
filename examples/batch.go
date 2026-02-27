package examples

import "errors"

type WhatsAppMessage struct {
	to           string
	name         string
	templateType string
	content      []byte
}

type SmsMessage struct {
	to      string
	name    string
	content []byte
}

var ErrInvalidBatchSize error = errors.New("invalid batch size")

func BatchWhatsApp(batch []WhatsAppMessage, size int) ([][]WhatsAppMessage, error) {
	if size <= 0 {
		return nil, ErrInvalidBatchSize
	}

	batchCapacity := (len(batch) + size - 1) / size

	res := make([][]WhatsAppMessage, 0, batchCapacity)

	for i := 0; i < len(batch); i += size {
		end := i + size
		if end > len(batch) {
			// if we get to the end of the batch stop there.
			end = len(batch)
		}
		res = append(res, batch[i:end])
	}

	return res, nil
}

func BatchSms(batch []SmsMessage, size int) ([][]SmsMessage, error) {
	if size <= 0 {
		return nil, ErrInvalidBatchSize
	}

	batchCapacity := len(batch) + size - 1/size
	res := make([][]SmsMessage, 0, batchCapacity) // just set the capacity

	for i := 0; i < len(batch); i += size {
		end := i + size
		if end > len(batch) {
			// if we get to the end of the batch stop there.
			end = len(batch)
		}
		res = append(res, batch[i:end])
	}

	return res, nil
}

func Batchh[TipoQualquer any](batch []TipoQualquer, size int) ([][]TipoQualquer, error) {
	if size <= 0 {
		return nil, ErrInvalidBatchSize
	}

	batchCapacity := len(batch) + size - 1/size
	res := make([][]TipoQualquer, 0, batchCapacity) // just set the capacity

	for i := 0; i < len(batch); i += size {
		end := i + size
		if end > len(batch) {
			// if we get to the end of the batch stop there.
			end = len(batch)
		}
		res = append(res, batch[i:end])
	}

	return res, nil
}

func Batch[TipoQualquer any](batch []TipoQualquer, size int) ([][]TipoQualquer, error) {
	// precisamos arredondar pra cima se o ultimo array for 'quebrado'
	if size <= 0 {
		return nil, ErrInvalidBatchSize
	}

	batchCapacity := len(batch) + size - 1/size
	res := make([][]TipoQualquer, 0, batchCapacity) // just set the capacity

	for i := 0; i < len(batch); i += size {
		end := i + size
		if end > len(batch) {
			// if we get to the end of the batch stop there.
			end = len(batch)
		}
		res = append(res, batch[i:end])
	}

	return res, ErrInvalidBatchSize
}

func main() {
	Batch([]byte("aksdj"), 10)
}
