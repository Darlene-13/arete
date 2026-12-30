package templates

type ribbonWord struct{ Word, Meaning string }

var headerWords = []ribbonWord{
	{"Areté", "becoming all you are meant to be"},
	{"Eudaimonia", "a life in full flower"},
	{"Sophrosyne", "a quiet, steady mind"},
	{"Kalokagathia", "the beautiful and the good, together"},
	{"Phronesis", "knowing what matters, and doing it"},
	{"Philia", "the love of true friends"},
	{"Ataraxia", "peace that nothing can shake"},
	{"Meraki", "putting your whole soul into your work"},
}

var footerWords = []ribbonWord{
	{"What you tend will grow", ""},
	{"Slowly is still forward", ""},
	{"Begin again, as often as you need", ""},
	{"Small days build beautiful lives", ""},
	{"Bloom at your own pace", ""},
	{"Rest is part of the work", ""},
	{"Be gentle, and keep going", ""},
	{"You are already becoming", ""},
}
