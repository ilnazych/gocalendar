package events

import "testing"

func TestIsValidTitle(t *testing.T) {
	str := "test"
	ok := IsValidTitle(str)
	if !ok {
		t.Errorf("Должно было быть true")
	}
	str1 := ""
	ok1 := IsValidTitle(str1)
	if ok1 {
		t.Errorf("Должно было быть false. Пустая строка")
	}

	str2 := "tiе"
	ok2 := IsValidTitle(str2)
	if !ok2 {
		t.Errorf("Должно было быть true. Ровно 3 символа")
	}

	str3 := "vjfndkfndkjfnvjkndfvjdnjkfvndjkvnjkdfnvjkdnjkfvnvnjkdfnjkvndfjkvnvdjkfnvjkdnfjkvvnfjdknvjkdfvfnjdknvfjkdfvfndjknvjdfvjfndkfndkjfnvjkndfvjdnjkfvndjkvnjkdfnvjkdnjkfvnvnjkdfnjkvndfjkvnvdjkfnvjkdnfjkvvnfjdknvjkdfvfnjdknvfjkdfvfndjknvjdfvjfndkfndkjfnvjkndfvjdnjkfvndjkvnjkdfnvjkdnjkfvnvnjkdfnjkvndfjkvnvdjkfnvjkdnfjkvvnfjdknvjkdfvfnjdknvfjkdfvfndjknvjdf"
	ok3 := IsValidTitle(str3)
	if ok3 {
		t.Errorf("Должно было быть false. Больше 50 символов")
	}

	str4 := "q"
	ok4 := IsValidTitle(str4)
	if ok4 {
		t.Errorf("Должно было быть false. Пустая строка")
	}
}
