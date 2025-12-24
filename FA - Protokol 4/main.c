#include <stdio.h>
#include <string.h>

int main() {
    // Nastavení hesla
    const char PASSWORD[] = "ABCDEF1234";
    
    // Proměnná pro uživatelský vstup
    char input[50];
    
    // Vyzvání uživatele k zadání hesla
    printf("Zadejte heslo: ");
    scanf("%49s", input);
    
    // Kontrola správnosti hesla
    if (strcmp(input, PASSWORD) == 0) {
        // Pokud se heslo shoduje
        printf("Přístup povolen! Tajný text je: 'Toto je tajná zpráva.'\n");
    } else {
        // Pokud se heslo neshoduje
        printf("Chyba: Nesprávné heslo!\n");
    }
    
    return 0;
}
