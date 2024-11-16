package helper_test

import (
	"fmt"
	"jwz_easy/app/api/internal/helper"
	"testing"
)

var priKey = `-----BEGIN demo-----
MIIEpQIBAAKCAQEA1kxMCRi/WprP9sO9yL3H+AbXTtIqRIWbNnAdhh9UwZ+nD0Cw
EwomgXqxuh7Eok/jyelAXmLcJjFu4bbC5EtE6YKEqtj3rAXGTOD4ShyK/D4lZrth
JEr8a7zq30eXTDlivhRa2zNADDllpbRhOQIiz4TQA69vDJxbe+TxA8Pep25Qyprs
juo/vxSz/EsZrJcBMqhvsPN8KAzicNwH1uz2DsEH5YNuAtiCydpyZl6JNdlUS4Pc
7s0hcQiGR/1TRL9qUxYWH2KYePWNoPW2ZMUU6StTwPaqvS0WdgccneslFeJ4p9qm
AjHWYebjOwTYc1tom1l7zR2+Fr/jE6sP9AETtwIDAQABAoIBADDjUQlWOvlJjh4G
g7pTCVadAOt7aKcfL8yYgTPC3AwcBvmk0UZWr3gkbH1AXa2Fujqq2sNtnDmeV2Ro
1EdOoJcA7pEnVEFLQ/Tv8dS+dDqdVtz77GpiLPnLLG3poCuEf/FLJXsSUw823OiT
oQZnZVegPfBJSnU/CmPWU+F/AsGBLvJ1goRt/uIBkCLnQ79BPNPqpalFG3O9duOt
tdgNQ0b7wFKrKgHCpRuXmaWs774RbumTbTfAwQNRBOUqB6VopJOXae7BQOuYOahU
c4i7eVtgsG9W7ZtPTDONEms4VIXCytMxjmQIi5jcbjmi5kqIQjjWNdCsCksV9EH0
RWw7iZECgYEA/oLHFuN/4EqTbafZ2aqGShXO57WdhmKM0c4TChnIosB3R2yGPFDA
6VH/s75ObLS4KybrnkR84+s/glyedXXi85w1C5EYetIyYmUIX4rYePSxXoWluICy
MemeCSjn1XLY8FKItLj8McajBhFPiiwvDwx+DDM+n4F+Am48d2vGmwkCgYEA141J
OkQSZD/YaMFi+cvoIiBVqP7d89bYzPcEnsftY/Y+QeDHJMT3neG6f7ElIXhKkEFN
sk7p2ebwNI/EFNUj5kOcIYOrmbCsgujP6GhICtfuptOquJAxr1WCvkjFvhw+I+jT
I8DYo6zH8jj6vTmeroBqWN1AYF2sUqZqg6JKKL8CgYEAyOhHbOQNj+qO0qMLr22T
MGxitjqBrRGihAQet3x/CyrPfcxHctl0TzpxlVwG4H0QXNAOcxMxW2Ha8ndWhvaW
PyPyI71YC6xeJZoHsBQUqfbPBQSPO0QsZoY6QJTP3YkZgyxDyhW0zz40dpe3qCUU
yNZdshfJuXQpGpYWmVa0orECgYEAuJKc362maf1Zm+nsjKWT8pTphLoo6EFSh8AF
Tsk3d19F1DdbjxqyRZkij3DqsIxGnNuuYj68dAASM4/fgU85XFUMfo43BHWKYtZk
IUgaWF6qVmPtTfj68n4wZCwAV1frxef51CWv3Ad5dupfmmSagiYn6kwaceoEQwmJ
L4pqIhUCgYEA0RyWF7HivNMpH7zkV0pxYc9xjjjb/flWOYgtbwB6rOZKyQIom5sE
CaQUoW7YC7Tx5QN5MsE0pEJnh1bVnAP9GxTCLQ8GhjSI/AON8f/UFksyXjSnY5RC
s4upsfXM6F9PV1LMDcOpqZNDlfqLUIx401ffaVBVPrnGFyyBcPdApgE=
-----END demo-----`

var pubKey = `-----BEGIN demo-----
MIIBCgKCAQEA1kxMCRi/WprP9sO9yL3H+AbXTtIqRIWbNnAdhh9UwZ+nD0CwEwom
gXqxuh7Eok/jyelAXmLcJjFu4bbC5EtE6YKEqtj3rAXGTOD4ShyK/D4lZrthJEr8
a7zq30eXTDlivhRa2zNADDllpbRhOQIiz4TQA69vDJxbe+TxA8Pep25Qyprsjuo/
vxSz/EsZrJcBMqhvsPN8KAzicNwH1uz2DsEH5YNuAtiCydpyZl6JNdlUS4Pc7s0h
cQiGR/1TRL9qUxYWH2KYePWNoPW2ZMUU6StTwPaqvS0WdgccneslFeJ4p9qmAjHW
YebjOwTYc1tom1l7zR2+Fr/jE6sP9AETtwIDAQAB
-----END demo-----`

func TestPem_GeneratePub(t *testing.T) {
	pem := helper.Pem{}
	res, err := pem.GeneratePub(priKey, "demo", nil)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(res))
}

func TestPem_GeneratePri(t *testing.T) {
	pem := helper.Pem{}
	res, err := pem.GeneratePri(2048, "demo", nil)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(res))
}

func TestPem_Decode(t *testing.T) {
	pem := helper.Pem{}

	enData, _ := pem.Encode([]byte("hello world"), []byte(pubKey))

	res, err := pem.Decode(enData, []byte(priKey))
	if err != nil {
		panic(err)
	}
	fmt.Println(string(res))
}

func TestPem_Encode(t *testing.T) {
	pem := helper.Pem{}
	res, err := pem.Encode([]byte("hello world"), []byte(pubKey))
	if err != nil {
		panic(err)
	}
	fmt.Println(string(res))
}
