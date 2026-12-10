package library
import ("testing"; "reflect")
func TestUniqueMods(t *testing.T) {
 got:=UniqueMods([]string{"/vehicles/day","/vehicles/week","/vehicles/month","/vehicles/bmw-m3","https://www.gta5-mods.com/vehicles/bmw-m3?x=1","https://evil.example/vehicles/bmw-m3","/maps/test-map"})
 want:=[]string{"https://www.gta5-mods.com/vehicles/bmw-m3","https://www.gta5-mods.com/maps/test-map"}
 if !reflect.DeepEqual(got,want){t.Fatalf("got %v want %v",got,want)}
}
