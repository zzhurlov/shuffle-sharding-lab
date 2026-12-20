package client

type Client struct {
	Domain string
	RPS    int
}

func New(domain string, rps int) *Client {
	return &Client{Domain: domain, RPS: rps}
}
