package models

type Message struct {
	MessagingProduct string `json:"messaging_product"`
	To               string `json:"to"`
	Type             string `json:"type"`
	Template         struct {
		Name     string `json:"name"`
		Language struct {
			Code string `json:"code"`
		} `json:"language"`
		Components []struct {
			Type       string `json:"type"`
			Parameters []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"parameters"`
		} `json:"components"`
	} `json:"template"`
}

type MessageRequest struct {
	To           string `json:"to"`
	TemplateName string `json:"name"`
	LangCode     string `json:"code"`
	Parameters   []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"parameters"`
}

func (r MessageRequest) ToMessage() Message {
	// Build a single body component wrapping the incoming parameters.
	components := []struct {
		Type       string `json:"type"`
		Parameters []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"parameters"`
	}{
		{
			Type:       "body",
			Parameters: r.Parameters,
		},
	}
	template := struct {
		Name     string `json:"name"`
		Language struct {
			Code string `json:"code"`
		} `json:"language"`
		Components []struct {
			Type       string `json:"type"`
			Parameters []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"parameters"`
		} `json:"components"`
	}{
		Name: r.TemplateName,
		Language: struct {
			Code string `json:"code"`
		}{
			Code: r.LangCode,
		},
		Components: components,
	}

	return Message{
		MessagingProduct: "whatsapp",
		To:               r.To,
		Type:             "template",
		Template:         template,
	}
}
