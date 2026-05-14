package parser

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type CurrencyRate struct {
	USD float64
	EUR float64
}

type MinFinResponse struct {
	USD struct {
		Buy  float64 `json:"buy"`
		Sale float64 `json:"sale"`
	} `json:"usd"`
	EUR struct {
		Buy  float64 `json:"buy"`
		Sale float64 `json:"sale"`
	} `json:"eur"`
}

var currentRates CurrencyRate

// UpdateRates отримує курси валют з різних API
func UpdateRates() {
	// Спробуємо кілька API джерел
	if tryOpenExchangeRates() {
		return
	}
	if tryPrivatBankAPI() {
		return
	}
	if tryMinFinHTML() {
		return
	}

	// Якщо все не спрацювало, використовуємо значення за умовчанням
	log.Println("Не вдалося отримати курси, використовуються значення за умовчанням")
	currentRates = CurrencyRate{
		USD: 41.5,
		EUR: 45.0,
	}
}

// tryOpenExchangeRates намагається отримати курси з Open Exchange Rates API
func tryOpenExchangeRates() bool {
	url := "https://api.exchangerate-api.com/v4/latest/UAH"

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	var result struct {
		Rates map[string]float64 `json:"rates"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return false
	}

	if usd, ok := result.Rates["USD"]; ok && usd > 0 {
		if eur, ok := result.Rates["EUR"]; ok && eur > 0 {
			currentRates = CurrencyRate{USD: 1 / usd, EUR: 1 / eur}
			log.Printf("Курси оновлено (Open Exchange): USD = %.2f, EUR = %.2f", currentRates.USD, currentRates.EUR)
			return true
		}
	}
	return false
}

// tryPrivatBankAPI намагається отримати курси з ПриватБанку
func tryPrivatBankAPI() bool {
	url := "https://api.privatbank.ua/p24api/pubinfo?json&exchange&coursid=5"

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	var result []struct {
		Ccy  string `json:"ccy"`
		Sale string `json:"sale"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return false
	}

	rates := CurrencyRate{}

	for _, item := range result {
		if item.Ccy == "USD" {
			if val, err := strconv.ParseFloat(item.Sale, 64); err == nil {
				rates.USD = val
			}
		}
		if item.Ccy == "EUR" {
			if val, err := strconv.ParseFloat(item.Sale, 64); err == nil {
				rates.EUR = val
			}
		}
	}

	if rates.USD > 0 && rates.EUR > 0 {
		currentRates = rates
		log.Printf("Курси оновлено (ПриватБанк): USD = %.2f, EUR = %.2f", rates.USD, rates.EUR)
		return true
	}
	return false
}

// tryMinFinHTML намагається спарсити дані з MinFin HTML
func tryMinFinHTML() bool {
	url := "https://minfin.com.ua/ua/currency/"

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return false
	}

	html := string(body)

	// Шукаємо курс USD (продаж)
	rates := CurrencyRate{}

	if idx := strings.Index(html, "USD"); idx != -1 {
		afterUSD := html[idx : idx+200]
		for i := 0; i < len(afterUSD); i++ {
			if (afterUSD[i] >= '0' && afterUSD[i] <= '9') || afterUSD[i] == '.' {
				start := i
				for i < len(afterUSD) && ((afterUSD[i] >= '0' && afterUSD[i] <= '9') || afterUSD[i] == '.') {
					i++
				}
				if val, err := strconv.ParseFloat(afterUSD[start:i], 64); err == nil && val > 20 && val < 50 {
					rates.USD = val
					break
				}
			}
		}
	}

	// Шукаємо курс EUR
	if idx := strings.Index(html, "EUR"); idx != -1 {
		afterEUR := html[idx : idx+200]
		for i := 0; i < len(afterEUR); i++ {
			if (afterEUR[i] >= '0' && afterEUR[i] <= '9') || afterEUR[i] == '.' {
				start := i
				for i < len(afterEUR) && ((afterEUR[i] >= '0' && afterEUR[i] <= '9') || afterEUR[i] == '.') {
					i++
				}
				if val, err := strconv.ParseFloat(afterEUR[start:i], 64); err == nil && val > 20 && val < 60 {
					rates.EUR = val
					break
				}
			}
		}
	}

	if rates.USD > 0 && rates.EUR > 0 {
		currentRates = rates
		log.Printf("Курси оновлено (MinFin HTML): USD = %.2f, EUR = %.2f", rates.USD, rates.EUR)
		return true
	}
	return false
}

// UpdateRatesFromHTML альтернативний парсер з HTML (якщо API не працює)
func UpdateRatesFromHTML() {
	url := "https://minfin.com.ua/ua/currency/"

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		log.Printf("Помилка запиту до HTML: %v", err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Помилка читання HTML: %v", err)
		return
	}

	html := string(body)

	// Шукаємо курс USD (продаж)
	usdIdx := strings.Index(html, "USD")
	if usdIdx != -1 {
		// Шукаємо число після USD
		afterUSD := html[usdIdx : usdIdx+200]
		// Простий парсинг - знаходимо перше число з плаваючою крапкою
		for i := 0; i < len(afterUSD); i++ {
			if (afterUSD[i] >= '0' && afterUSD[i] <= '9') || afterUSD[i] == '.' {
				start := i
				for i < len(afterUSD) && (afterUSD[i] >= '0' && afterUSD[i] <= '9' || afterUSD[i] == '.') {
					i++
				}
				if val, err := strconv.ParseFloat(afterUSD[start:i], 64); err == nil && val > 0 && val < 100 {
					currentRates.USD = val
					break
				}
			}
		}
	}

	// Шукаємо курс EUR
	eurIdx := strings.Index(html, "EUR")
	if eurIdx != -1 {
		afterEUR := html[eurIdx : eurIdx+200]
		for i := 0; i < len(afterEUR); i++ {
			if (afterEUR[i] >= '0' && afterEUR[i] <= '9') || afterEUR[i] == '.' {
				start := i
				for i < len(afterEUR) && (afterEUR[i] >= '0' && afterEUR[i] <= '9' || afterEUR[i] == '.') {
					i++
				}
				if val, err := strconv.ParseFloat(afterEUR[start:i], 64); err == nil && val > 0 && val < 100 {
					currentRates.EUR = val
					break
				}
			}
		}
	}

	if currentRates.USD > 0 && currentRates.EUR > 0 {
		log.Printf("Курси (HTML) оновлено: USD = %.2f, EUR = %.2f", currentRates.USD, currentRates.EUR)
	}
}

// IndexHandler обробляє головну сторінку
func IndexHandler(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html lang="uk">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Калькулятор курсів валют</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        body {
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            display: flex;
            justify-content: center;
            align-items: center;
            padding: 20px;
        }
        .container {
            background: white;
            border-radius: 20px;
            box-shadow: 0 20px 60px rgba(0,0,0,0.3);
            padding: 40px;
            max-width: 500px;
            width: 100%;
        }
        h1 {
            color: #333;
            margin-bottom: 10px;
            text-align: center;
        }
        .subtitle {
            text-align: center;
            color: #666;
            margin-bottom: 30px;
            font-size: 14px;
        }
        .rates {
            background: #f0f0f0;
            border-radius: 10px;
            padding: 15px;
            margin-bottom: 30px;
            display: flex;
            justify-content: space-around;
        }
        .rate-item {
            text-align: center;
        }
        .rate-currency {
            font-size: 20px;
            font-weight: bold;
            color: #667eea;
        }
        .rate-value {
            font-size: 24px;
            font-weight: bold;
            color: #333;
        }
        .converter {
            margin-top: 20px;
        }
        .input-group {
            margin-bottom: 20px;
        }
        label {
            display: block;
            margin-bottom: 8px;
            color: #333;
            font-weight: 500;
        }
        input, select {
            width: 100%;
            padding: 12px;
            border: 2px solid #e0e0e0;
            border-radius: 8px;
            font-size: 16px;
            transition: border-color 0.3s;
        }
        input:focus, select:focus {
            outline: none;
            border-color: #667eea;
        }
        button {
            width: 100%;
            padding: 12px;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            border: none;
            border-radius: 8px;
            font-size: 16px;
            font-weight: bold;
            cursor: pointer;
            transition: transform 0.2s;
        }
        button:hover {
            transform: translateY(-2px);
        }
        .result {
            margin-top: 20px;
            padding: 20px;
            background: #f8f9fa;
            border-radius: 10px;
            text-align: center;
        }
        .result-value {
            font-size: 28px;
            font-weight: bold;
            color: #667eea;
        }
        .last-update {
            text-align: center;
            margin-top: 20px;
            font-size: 12px;
            color: #999;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>Калькулятор валют</h1>
        <div class="subtitle">Курси з minfin.com.ua</div>
        
        <div class="rates" id="rates">
            <div class="rate-item">
                <div class="rate-currency">USD</div>
                <div class="rate-value" id="usd-rate">—</div>
            </div>
            <div class="rate-item">
                <div class="rate-currency">EUR</div>
                <div class="rate-value" id="eur-rate">—</div>
            </div>
        </div>
        
        <div class="converter">
            <div class="input-group">
                <label>Сума:</label>
                <input type="number" id="amount" placeholder="Введіть суму" value="100">
            </div>
            
            <div class="input-group">
                <label>З валюти:</label>
                <select id="from">
                    <option value="UAH">Гривня (UAH)</option>
                    <option value="USD">Долар (USD)</option>
                    <option value="EUR">Євро (EUR)</option>
                </select>
            </div>
            
            <div class="input-group">
                <label>У валюту:</label>
                <select id="to">
                    <option value="USD">Долар (USD)</option>
                    <option value="EUR">Євро (EUR)</option>
                    <option value="UAH">Гривня (UAH)</option>
                </select>
            </div>
            
            <button onclick="convert()">Конвертувати</button>
            
            <div class="result">
                <div>Результат:</div>
                <div class="result-value" id="result">—</div>
            </div>
        </div>
        
        <div class="last-update" id="last-update"></div>
    </div>
    
    <script>
        let currentRates = { usd: 0, eur: 0 };
        
        // Отримання курсів
        async function fetchRates() {
            try {
                const response = await fetch('/api/rates');
                const data = await response.json();
                currentRates = data;
                document.getElementById('usd-rate').textContent = data.usd.toFixed(2);
                document.getElementById('eur-rate').textContent = data.eur.toFixed(2);
                document.getElementById('last-update').textContent = 'Оновлено: ' + new Date().toLocaleTimeString();
            } catch (error) {
                console.error('Помилка:', error);
            }
        }
        
        // Конвертація
        async function convert() {
            const amount = document.getElementById('amount').value;
            const from = document.getElementById('from').value;
            const to = document.getElementById('to').value;
            
            if (!amount || amount <= 0) {
                alert('Введіть коректну суму');
                return;
            }
            
            try {
                const response = await fetch('/api/convert', {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/json'
                    },
                    body: JSON.stringify({
                        amount: parseFloat(amount),
                        from: from,
                        to: to
                    })
                });
                
                const data = await response.json();
                document.getElementById('result').textContent = data.result.toFixed(2) + ' ' + data.to;
            } catch (error) {
                console.error('Помилка:', error);
                document.getElementById('result').textContent = 'Помилка';
            }
        }
        
        // Оновлюємо курси кожні 30 секунд
        fetchRates();
        setInterval(fetchRates, 30000);
    </script>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, html)
}

// RatesHandler API для отримання курсів
func RatesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]float64{
		"usd": currentRates.USD,
		"eur": currentRates.EUR,
	})
}

// ConvertHandler API для конвертації
func ConvertHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Amount float64 `json:"amount"`
		From   string  `json:"from"`
		To     string  `json:"to"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Конвертуємо все в UAH спочатку
	var uahAmount float64

	switch req.From {
	case "UAH":
		uahAmount = req.Amount
	case "USD":
		uahAmount = req.Amount * currentRates.USD
	case "EUR":
		uahAmount = req.Amount * currentRates.EUR
	default:
		http.Error(w, "Invalid currency", http.StatusBadRequest)
		return
	}

	// Конвертуємо з UAH в потрібну валюту
	var result float64
	switch req.To {
	case "UAH":
		result = uahAmount
	case "USD":
		if currentRates.USD > 0 {
			result = uahAmount / currentRates.USD
		} else {
			result = 0
		}
	case "EUR":
		if currentRates.EUR > 0 {
			result = uahAmount / currentRates.EUR
		} else {
			result = 0
		}
	default:
		http.Error(w, "Invalid currency", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"result": result,
		"to":     req.To,
	})
}

// GetRates повертає поточні курси
func GetRates() CurrencyRate {
	return currentRates
}

// StartBackgroundUpdates запускає фоновий парсинг курсів
func StartBackgroundUpdates(interval time.Duration) {
	go func() {
		UpdateRates()
		for range time.Tick(interval) {
			UpdateRates()
		}
	}()
}
