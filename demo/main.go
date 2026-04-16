package main

import (
	"fmt"
	"example.com/sea"
	"example.com/waterbody"
)

func main() {
	// Создание экземпляров
	baikal := waterbody.NewWaterBody("Байкал", 31722, "Россия", 1642, 0.1)
	black := sea.NewSea("Чёрное море", 436400, "Россия", 2212, 18, "Атлантический")

	// Вывод характеристик и вызов методов
	fmt.Println("=== Озеро Байкал ===")
	fmt.Println(baikal.Explore())
	fmt.Println(baikal.AddArea(100))
	fmt.Println(baikal.Deepen(50))
	fmt.Println(baikal.Pollute())
	fmt.Println(baikal.ChangeSalt(0.5))
	
	fmt.Println("\nХарактеристики Байкала:")
	fmt.Printf("  Имя: %s\n", baikal.GetName())
	fmt.Printf("  Площадь: %.2f км²\n", baikal.GetArea())
	fmt.Printf("  Глубина: %.2f м\n", baikal.GetDepth())
	fmt.Printf("  Чистота: %v\n", baikal.IsClean())

	fmt.Println("\n=== Чёрное море ===")
	fmt.Println(black.Freeze())
	fmt.Println(black.AddPort())
	fmt.Println(black.AddPort())
	fmt.Println(black.RemovePort())
	fmt.Println(black.Storm())
	
	fmt.Println("\nХарактеристики Чёрного моря:")
	fmt.Printf("  Имя: %s\n", black.GetName())
	fmt.Printf("  Площадь: %.2f км²\n", black.GetArea())
	fmt.Printf("  Глубина: %.2f м\n", black.GetDepth())
	fmt.Printf("  Океан: %s\n", black.GetOcean())
	fmt.Printf("  Портов: %d\n", black.GetPorts())
}
