package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/dal/mysql"
	"github.com/cloudwego/biz-demo/gomall/app/product/biz/model"
	"github.com/cloudwego/biz-demo/gomall/app/product/conf"
	"github.com/cloudwego/biz-demo/gomall/common/mtl"
	"github.com/joho/godotenv"
	"gopkg.in/natefinch/lumberjack.v2"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestInit(t *testing.T) {
	_ = godotenv.Load()
	mtl.InitLog(&lumberjack.Logger{
		Filename:   conf.GetConf().Kitex.LogFileName,
		MaxSize:    conf.GetConf().Kitex.LogMaxSize,
		MaxBackups: conf.GetConf().Kitex.LogMaxBackups,
		MaxAge:     conf.GetConf().Kitex.LogMaxAge,
	})
	mtl.InitTracing(serviceName)
	mtl.InitMetric(serviceName, conf.GetConf().Kitex.MetricsPort, conf.GetConf().Registry.RegistryAddress[0])
	/*list, err := readProductsFromCSV("./datawithcate_dedup.csv")
	if err != nil {
		panic(err)
	}
	for i, p := range list {
		if err := mysql.GetDB().Create(&p).Error; err != nil {
			panic(fmt.Errorf("insert product index %d item_id %s failed: %w", i, p.ItemId, err))
		}
	}*/

	if err := updateProductShopIDs(); err != nil {
		panic(err)
	}
}

// Method 1: read categories from JSON file (kept for reference)
func readCategoriesFromFile(filename string) ([]*model.Category, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("read file failed: %v", err)
	}

	var categories []*model.Category
	if err := json.Unmarshal(data, &categories); err != nil {
		return nil, fmt.Errorf("json unmarshal failed: %v", err)
	}

	return categories, nil
}

func readProductsFromFile(filename string) ([]*model.Product, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("read file failed: %v", err)
	}

	var product []*model.Product
	if err := json.Unmarshal(data, &product); err != nil {
		return nil, fmt.Errorf("json unmarshal failed: %v", err)
	}

	return product, nil
}

func readProductsFromCSV(filename string) ([]*model.Product, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("open csv failed: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.TrimLeadingSpace = true

	rows, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read csv failed: %w", err)
	}
	if len(rows) <= 1 {
		return nil, fmt.Errorf("csv has no data rows")
	}

	var products []*model.Product
	for i, row := range rows[1:] {
		if len(row) < 9 {
			return nil, fmt.Errorf("row %d has %d columns, want 9", i+2, len(row))
		}

		itemID := strings.TrimSpace(row[0])
		title := strings.TrimSpace(row[1])
		shop := strings.TrimSpace(row[2])
		price, err := parseFloat(row[3])
		if err != nil {
			fmt.Errorf("row %d price parse failed: %w", i+2, err)
			price = math.MaxFloat32
		}
		location := strings.TrimSpace(row[4])
		realSales := parseIntDigits(row[5])
		imageURL := strings.TrimSpace(row[6])
		tagList := parseStringList(row[7])

		products = append(products, &model.Product{
			ItemId:      itemID,
			Title:       title,
			Description: "",
			ShopId:      0,
			Brand:       shop,
			Images:      model.JSONSlice(nonEmptySlice(imageURL)),
			Price:       price,
			Procity:     location,
			RealSales:   realSales,
			Rating:      0,
			ReviewCount: 0,
			TopReview:   "",
			Features:    model.JSONSlice{},
			Tags:        model.JSONSlice(tagList),
		})
	}

	return products, nil
}

func parseFloat(s string) (float32, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, nil
	}
	f, err := strconv.ParseFloat(s, 32)
	if err != nil {
		return 0, err
	}
	return float32(f), nil
}

var digitRegexp = regexp.MustCompile(`\d+`)

func parseIntDigits(s string) int {
	matches := digitRegexp.FindAllString(s, -1)
	if len(matches) == 0 {
		return 0
	}
	joined := strings.Join(matches, "")
	val, err := strconv.Atoi(joined)
	if err != nil {
		return 0
	}
	return val
}

func parseStringList(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}

	if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") {
		inner := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(s, "["), "]"))
		if inner == "" {
			return nil
		}

		if strings.HasPrefix(inner, "\"") {
			var out []string
			if err := json.Unmarshal([]byte(s), &out); err == nil {
				return out
			}
		}

		parts := strings.Split(inner, "', '")
		if len(parts) == 1 {
			parts = strings.Split(inner, "','")
		}
		var out []string
		for _, p := range parts {
			p = strings.TrimSpace(p)
			p = strings.Trim(p, "'")
			if p != "" {
				out = append(out, p)
			}
		}
		return out
	}

	return nonEmptySlice(s)
}

func nonEmptySlice(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return []string{s}
}

func updateProductShopIDs() error {
	db := mysql.GetDB()
	result := db.Exec(`UPDATE product p
JOIN shop s ON p.brand = s.name
SET p.shop_id = s.id`)
	if result.Error != nil {
		return fmt.Errorf("update product.shop_id failed: %w", result.Error)
	}
	return nil
}
