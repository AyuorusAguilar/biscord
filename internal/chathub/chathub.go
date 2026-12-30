package chathub

import (
	"context"
	"sync"
	"time"

	"github.com/AyuorusAguilar/Biscord/internal/db"
	"github.com/gorilla/websocket"
)

type Message struct {
	ID        int64     `json:"id"`
	Content   string    `json:"content"`
	Sender    string    `json:"username"`
	SenderID  int64     `json:"userid"`
	CreatedAt time.Time `json:"created_at"`
}
type Payload struct {
	Msg     Message `json:"message"`
	Channel int64   `json:"channel"`
	sender  int64
}

type Client struct {
	userid   int64
	username string

	websoke *websocket.Conn

	// Channels
	hubchan   chan Payload // Write
	Inboxchan chan Payload // Read

	// Context and WaitGroup!
	ctx           context.Context
	ctxCancelFunc context.CancelFunc
	waitGroup     sync.WaitGroup
	OnceDo        sync.Once

	// Write on db function
	registerMsg func(ctx context.Context, arg db.SendMessageParams) (db.Message, error)
}

func NewClient(userid int64, username string, websoke *websocket.Conn, hubchan chan Payload, writeFunc func(ctx context.Context, arg db.SendMessageParams) (db.Message, error)) *Client {
	ctx, canclfunc := context.WithCancel(context.Background())
	return &Client{
		userid:   userid,
		username: username,
		websoke:  websoke,

		hubchan:   hubchan,
		Inboxchan: make(chan Payload),

		ctx:           ctx,
		ctxCancelFunc: canclfunc,
		waitGroup:     sync.WaitGroup{},
		OnceDo:        sync.Once{},
		registerMsg:   writeFunc,
	}
}

func (self *Client) Run() {
	self.waitGroup.Add(2)

	go func() {
		defer self.waitGroup.Done()
		self.listen()
	}()

	go func() {
		defer self.waitGroup.Done()
		self.serve()
	}()

	self.waitGroup.Wait()
	// Well, I initially added the waitGroup to
	// help me make sure both routines were done
	// by the time I closed the websocket
	// connection, and then I realized it was
	// better to have a stop() function, but the
	// waitGroup is already there so I don't
	// really want to remove it. Also, it kinda
	// feels right to only exit when both
	// gorutines are done, so, I guess I'll leave
	// it there.<>
}

func (self *Client) stop() {
	self.OnceDo.Do(func() {
		// To do: Maybe it should call himself the hub to deletion?
		// Maybe not. Actually, that should be the enpoint that
		// instantiaited the Client in the first place>
		self.websoke.Close()
		self.ctxCancelFunc()
	})
}

func (self *Client) serve() {
	// It was botherning me that I was calling
	// Done() every iteration of the for cycle,
	// so I saved it once here. The difference
	// in performance is probably irrelevant,
	// but fuck it, I'm doing it anyways.
	doneandusted := self.ctx.Done()

	for {
		select {
		case Pload, ok := <-self.Inboxchan:
			if !ok {
				self.stop()
				return
			}

			err := self.websoke.WriteJSON(Pload)
			if err != nil {
				self.stop()
				return
			}
		case _, _ = <-doneandusted:
			self.stop()
			return
		}
	}
}

func (self *Client) listen() {
	type msgCon struct {
		Content string `json:"content"`
		Channel int64  `json:"channel"`
	}
	for {
		var pload msgCon
		err := self.websoke.ReadJSON(&pload)
		if err != nil {
			self.stop()
			return
		}

		if pload.Content == "" {
			continue
		}

		Mesg, err := self.registerMsg(self.ctx, db.SendMessageParams{
			Senderid:  self.userid,
			Channelid: pload.Channel,
			Content:   pload.Content,
		})
		if err != nil {
			self.stop()
			return
		}

		self.hubchan <- Payload{
			Channel: pload.Channel,
			Msg: Message{
				ID:        Mesg.ID,
				Content:   Mesg.Content,
				SenderID:  self.userid,
				Sender:    self.username,
				CreatedAt: Mesg.CreatedAt,
			},
		}
	}
}

type Listener struct {
	inbox    chan Payload
	channels []int64
}

type ChatHub struct {
	// I really don't like what I ended up here
	// with, I feels redundant enough to make me
	// uncomfortable. But I doubt I'm gonna find
	// something better by just thinking thorugh
	// it really hard. <>
	onlineUsers      map[int64]*Listener
	channelListeners map[int64]map[int64]struct{}

	// There's really no reason right now to have
	// a read/write lock right now, a normal
	// lock would suffice. But doing it like this
	// since the start will allow me to do
	// concurrent readings for incoming messages
	// in the future
	mu sync.RWMutex

	// Tis is the channel it listens to. Ideally
	// buffered, so we won't stop too many
	// gorutines.
	Hubchan chan Payload

	// In the future, I'd like to make it a bit
	// more scalable, making a new channel and a
	// new listener gorutine when the number of
	// users grow or even after implementing some
	// kind of message per seccond messurement.
	// But yes, for now, there's going to be a
	// single gorutine listening.
}

// Methods to handle comms

func (self *ChatHub) Listen() {
	for {
		pload, ok := <-self.Hubchan
		if !ok {
			return
		}
		self.mu.RLock()
		for userid := range self.channelListeners[pload.Channel] {
			if userid == pload.sender {
				continue
			}
			Listener, ok := self.onlineUsers[userid]
			if !ok {
				// To do: This shouldn't happen in the first
				// place, but we have concurrent routines
				// reading the map, so idk, maybe we should
				// make sure to handle the case that it
				// happens somehow. Anyways, what I mean is
				// that whenever a user disconects, all its
				// registries on the ChannelListeners map
				// should be deleted before we delete it
				// from the OnlineUsers map.<>
				continue
			}
			Listener.inbox <- pload
		}
		self.mu.RUnlock()
	}
}

// Constructor
func NewHub() *ChatHub {
	return &ChatHub{
		onlineUsers:      make(map[int64]*Listener),
		channelListeners: make(map[int64]map[int64]struct{}),
		mu:               sync.RWMutex{},
		Hubchan:          make(chan Payload),
	}
}

// Methods to manage Users and Channel access

func (self *ChatHub) RegisterClient(chanchanchanchan chan Payload, userid int64, channelsToListen []int64) {
	self.mu.Lock()
	self.onlineUsers[userid] = &Listener{
		inbox:    chanchanchanchan,
		channels: channelsToListen,
	}

	for _, chanid := range channelsToListen {
		if _, ok := self.channelListeners[chanid]; !ok {
			self.channelListeners[chanid] = make(map[int64]struct{})
		}
		self.channelListeners[chanid][userid] = struct{}{}
	}
	self.mu.Unlock()
}

func (self *ChatHub) LogOutClient(userid int64) {
	self.mu.Lock()

	for _, chanid := range self.onlineUsers[userid].channels {
		delete(self.channelListeners[chanid], userid)
	}

	delete(self.onlineUsers, userid)

	self.mu.Unlock()
}

func (self *ChatHub) AddAccess(userid int64, chanid int64) {
	self.mu.RLock()
	_, ok := self.onlineUsers[userid]
	if !ok {
		return
	}
	self.mu.RUnlock()

	self.mu.Lock()
	self.channelListeners[chanid][userid] = struct{}{}
	self.onlineUsers[userid].channels = append(self.onlineUsers[userid].channels, chanid)
}

func (self *ChatHub) RemoveAccess(userid int64, chanid int64) {
	self.mu.RLock()
	_, ok := self.onlineUsers[userid]
	if !ok {
		return
	}
	self.mu.RUnlock()

	self.mu.Lock()
	delete(self.channelListeners[chanid], userid)
	self.onlineUsers[userid].channels = append(self.onlineUsers[userid].channels, chanid)
}
