package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"strings"
)

// Režimy skrývání
const (
	ModeText = 0
	ModeFile = 1
)

// Způsoby ukládání
const (
	EveryPixel = iota // 0: Každý pixel
	EvenPixel         // 1: Sudý pixel
	OddPixel          // 2: Lichý pixel
	EdgePixel         // 3: Pixel na hraně
)

// Velikost hlavičky (sjednoceno na 70 B)
const (
	HeaderSize     = 1 + 1 + 64 + 4 // mode(1B) + method(1B) + filename(64B) + totalBits(4B) = 70 B
	HeaderSizeBits = HeaderSize * 8 // 560 bitů
)

func main() {
	// --- Nastavení přes argumenty příkazové řádky ---
	inputImagePtr := flag.String("in", "input.png", "Vstupní obrázek PNG.")
	outputImagePtr := flag.String("out", "output.png", "Výstupní obrázek PNG.")
	hideContentPtr := flag.String("data", "Ahoj, toto je tajná zpráva skrytá v LSB!", "Text nebo cesta k souboru ke skrytí.")
	modePtr := flag.String("mode", "text", "Režim skrývání: 'text' nebo 'file'.")
	methodPtr := flag.String("method", "every", "Metoda ukládání: 'every', 'even', 'odd', nebo 'edge'.")

	flag.Parse()

	// --- Převod argumentů na konstanty ---

	// Způsob ukládání
	var storageMethod int
	switch strings.ToLower(*methodPtr) {
	case "even":
		storageMethod = EvenPixel
	case "odd":
		storageMethod = OddPixel
	case "edge":
		storageMethod = EdgePixel
	case "every":
		storageMethod = EveryPixel
	default:
		fmt.Printf("Varování: Neznámá metoda '%s', použije se 'every'.\n", *methodPtr)
		storageMethod = EveryPixel
	}

	// Režim skrývání a data
	var mode int
	var data []byte
	var hideFileName string

	if strings.ToLower(*modePtr) == "file" {
		mode = ModeFile
		hideFileName = *hideContentPtr

		// Načtení dat ze souboru
		fileData, err := os.ReadFile(hideFileName)
		if err != nil {
			fmt.Printf("Chyba: Nepodařilo se načíst soubor ke skrytí '%s': %v\n", hideFileName, err)
			return
		}
		data = fileData
		fmt.Printf("Režim: Soubor. Načteno %d bajtů ze souboru '%s'.\n", len(data), hideFileName)
	} else {
		mode = ModeText
		hideFileName = "text" // Placeholder pro hlavičku, aby tam nebylo nic matoucího
		data = []byte(*hideContentPtr)
		fmt.Printf("Režim: Text. Délka textu: %d bajtů.\n", len(data))
	}

	// --- Načtení obrázku ---
	imgFile, err := os.Open(*inputImagePtr)
	if err != nil {
		fmt.Printf("Chyba: Nepodařilo se načíst vstupní obrázek '%s'. Ujistěte se, že soubor existuje. Detaily: %v\n", *inputImagePtr, err)
		return
	}
	defer imgFile.Close()
	img, _, err := image.Decode(imgFile)
	if err != nil {
		panic(err)
	}

	// --- Kontrola kapacity obrázku ---
	bounds := img.Bounds()
	totalPixels := bounds.Dx() * bounds.Dy()
	totalBitsNeeded := (len(data) * 8) + HeaderSizeBits

	// Odhad dostupných bitů na základě metody
	availableBits := totalPixels
	// NOTE: Prvních 16 bitů (mode/method) je zapsáno do EveryPixel, zbytek podle metody.

	if storageMethod == EvenPixel || storageMethod == OddPixel {
		// Použije se jen polovina pixelů pro zbytek dat
		availableBits = 16 + (totalPixels-16)/2
	} else if storageMethod == EdgePixel {
		w, h := bounds.Dx(), bounds.Dy()
		// Přesný výpočet bitů na hraně: 2 * (šířka) + 2 * (výška - 2)
		edgePixels := 2*w + 2*(h-2)
		// Velmi hrubý odhad kapacity
		availableBits = 16 + edgePixels
	}

	// Použijeme zjednodušený odhad.
	if totalBitsNeeded > availableBits {
		fmt.Printf("Chyba: Obrázek je příliš malý pro skrytí dat.\nPotřeba: %d bitů (Payload: %d, Hlavička: %d), Dostupné (odhad): %d bitů.\n", totalBitsNeeded, len(data)*8, HeaderSizeBits, availableBits)
		return
	}

	// --- Přidání hlavičky ---
	header := make([]byte, HeaderSize) // 70 B

	// Nastavení metadat
	header[0] = byte(mode) & 0x1
	header[1] = byte(storageMethod) & 0xF

	// Název souboru (pouze pro ModeFile, jinak 64x0)
	if mode == ModeFile {
		nameBytes := []byte(hideFileName)
		if len(nameBytes) > 64 {
			nameBytes = nameBytes[:64]
			fmt.Println("Varování: Název souboru byl zkrácen na 64 znaků.")
		}
		copy(header[2:], nameBytes)
	} else {
		// Vyplnění 64 bajtů pro název nulami
		for i := 2; i < 66; i++ {
			header[i] = 0
		}
	}

	// Počet bitů s informacemi (pouze payload, ne hlavička)
	binary.BigEndian.PutUint32(header[66:], uint32(len(data)*8))

	dataWithHeader := append(header, data...)

	// --- Skrytí dat ---
	// Původní metoda se nyní používá jako primární, ale hideDataLSB ji pro prvních 16 bitů přepíše na EveryPixel.
	outImg := hideDataLSB(img, dataWithHeader, storageMethod)

	// --- Uložení výsledku ---
	outFile, err := os.Create(*outputImagePtr)
	if err != nil {
		panic(err)
	}
	defer outFile.Close()
	if err := png.Encode(outFile, outImg); err != nil {
		panic(err)
	}

	fmt.Println("--------------------------------------------------")
	fmt.Println("Data byla úspěšně skryta do obrázku:", *outputImagePtr)

	// --- Nyní čteme zpět ---
	fmt.Println("--------------------------------------------------")
	fmt.Println("Začíná zpětné čtení pro ověření...")

	outFileForRead, err := os.Open(*outputImagePtr)
	if err != nil {
		panic(err)
	}
	defer outFileForRead.Close()
	readImg, _, err := image.Decode(outFileForRead)
	if err != nil {
		panic(err)
	}

	readData, fileName, readMode, readMethod := readDataLSB(readImg)

	// Pomocná funkce pro převod metody na řetězec
	methodToString := func(m int) string {
		switch m {
		case EveryPixel:
			return "EveryPixel"
		case EvenPixel:
			return "EvenPixel"
		case OddPixel:
			return "OddPixel"
		case EdgePixel:
			return "EdgePixel"
		default:
			return "Neznámá"
		}
	}

	fmt.Printf("Zjištěná metoda skrytí: %s\n", methodToString(readMethod))

	// --- Výpis / Uložení přečtených dat ---
	if readMode == ModeText {
		fmt.Println("\nPřečtený režim: Text")
		fmt.Println("Přečtený text:", string(readData))
		if string(readData) == *hideContentPtr {
			fmt.Println("Ověření: Data odpovídají původnímu textu. (OK)")
		} else {
			fmt.Println("Ověření: Data se neshodují s původním textem. (CHYBA)")
		}
	} else {
		readFileName := "read_" + fileName
		// Znovu načteme původní data pro přesné porovnání (při ModeFile)
		originalData, readErr := os.ReadFile(hideFileName)

		err = os.WriteFile(readFileName, readData, 0644)
		if err != nil {
			panic(err)
		}
		fmt.Println("\nPřečtený režim: Soubor")
		fmt.Println("Přečtený název souboru:", fileName)
		fmt.Println("Přečtený soubor byl uložen jako:", readFileName)

		if readErr == nil && fileName == hideFileName && bytes.Equal(readData, originalData) {
			fmt.Println("Ověření: Data odpovídají původnímu souboru. (OK)")
		} else {
			fmt.Println("Ověření: Nesoulad v datech nebo názvu souboru. (CHYBA)")
		}
	}
	fmt.Println("--------------------------------------------------")
}

// Funkce pro LSB skrytí dat
func hideDataLSB(img image.Image, data []byte, method int) image.Image {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	out := image.NewRGBA(bounds)

	bitIndex := 0 // Index aktuálního bitu z `data`
	totalBits := len(data) * 8

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			p := img.At(x, y)
			r, g, b, a := p.RGBA()
			r8 := uint8(r >> 8)
			g8 := uint8(g >> 8)
			b8 := uint8(b >> 8)
			a8 := uint8(a >> 8)

			// Nejdříve zkopírujeme pixel do výstupního obrázku
			out.Set(x, y, color.RGBA{r8, g8, b8, a8})

			// Zjištění metody pro zápis. Prvních 16 bitů (Mode/Method) je vždy zapsáno jako EveryPixel,
			// aby se spolehlivě zjistila metoda při čtení.
			writeMethod := method
			if bitIndex < 16 {
				writeMethod = EveryPixel
			}

			// Zápis se provede POUZE, pokud pixel splňuje writeMethod A zbývají data
			if shouldWritePixel(x, y, w, h, writeMethod) && bitIndex < totalBits {
				// Vezmi další bit ze skrytých dat
				byteIndex := bitIndex / 8
				bitPos := 7 - (bitIndex % 8)
				bit := (data[byteIndex] >> bitPos) & 1

				// Zapiš bit do LSB červeného kanálu (R8)
				r8 = (r8 & 0xFE) | bit

				// Aktualizuj výstupní pixel s novou hodnotou R
				out.Set(x, y, color.RGBA{r8, g8, b8, a8})

				bitIndex++ // Posuň index bitu
			}
		}
	}

	return out
}

// Funkce určuje, jestli píxel odpovídá zvolenému způsobu ukládání
func shouldWritePixel(x, y, w, h, method int) bool {
	switch method {
	case EveryPixel:
		return true
	case EvenPixel:
		// Sudý, pokud je součet souřadnic sudý
		return (x+y)%2 == 0
	case OddPixel:
		// Lichý, pokud je součet souřadnic lichý
		return (x+y)%2 != 0
	case EdgePixel:
		// Pixel na hraně
		return x == 0 || y == 0 || x == w-1 || y == h-1
	default:
		return true
	}
}

// --- Čtení dat ze skrytého obrázku (Opraveno pro konzistentní čtení) ---
func readDataLSB(img image.Image) ([]byte, string, int, int) {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()

	// Hlavička a data budou dekódovány postupně
	header := make([]byte, HeaderSize)
	var data []byte

	// Index pro celkový počet přečtených bitů (hlavička + data)
	consumedBits := 0

	// Metoda a celkový počet bitů payloadu (budou zjištěny z hlavičky)
	var method int
	var totalPayloadBits int

	// Projdeme VŠECHNY pixely obrázku
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			// Čtení LSB bitu z R kanálu
			p := img.At(x, y)
			r, _, _, _ := p.RGBA()
			r8 := uint8(r >> 8)
			bit := r8 & 1

			// --- Logika čtení, která zohledňuje, zda byl bit zapsán ---

			// 1. Před zjištěním metody (prvních 16 bitů) VŽDY čteme, protože byly zapsány pomocí EveryPixel.
			if consumedBits < 16 {
				byteIndex := consumedBits / 8
				bitPos := 7 - (consumedBits % 8)
				header[byteIndex] |= bit << bitPos

				if consumedBits == 15 {
					method = int(header[1] & 0xF) // Zjištěná metoda
				}

				consumedBits++

			} else {
				// 2. Po zjištění metody, čteme pouze z pixelů, které odpovídají ZJIŠTĚNÉ metodě.

				if !shouldWritePixel(x, y, w, h, method) {
					continue // Tento pixel se přeskočí, protože do něj nebylo psáno
				}

				if consumedBits < HeaderSizeBits {
					// Čtení zbytku hlavičky (bit 16 až 559)
					byteIndex := consumedBits / 8
					bitPos := 7 - (consumedBits % 8)
					header[byteIndex] |= bit << bitPos

					if consumedBits == HeaderSizeBits-1 {
						// Po přečtení celé hlavičky dekódujeme totalPayloadBits
						totalPayloadBits = int(binary.BigEndian.Uint32(header[66:]))

						// Inicializujeme pole pro data
						if totalPayloadBits > 0 {
							data = make([]byte, totalPayloadBits/8)
						} else {
							data = make([]byte, 0)
						}
					}

					consumedBits++

				} else if totalPayloadBits > 0 && consumedBits < HeaderSizeBits+totalPayloadBits {
					// Čtení dat (payload)
					dataBitIndex := consumedBits - HeaderSizeBits
					byteIndex := dataBitIndex / 8
					bitPos := 7 - (dataBitIndex % 8)
					data[byteIndex] |= bit << bitPos
					consumedBits++
				} else {
					// Přečteno vše, ukoncime
					goto endReading
				}
			}
		}
	}

endReading:

	// Dekódování zbývajících hodnot z hlavičky (Mode, FileName)
	mode := int(header[0] & 1)
	fileName := string(bytes.Trim(header[2:66], "\x00"))

	return data, fileName, mode, method
}
