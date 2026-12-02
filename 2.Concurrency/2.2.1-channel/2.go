func (s *Service) Handle(ctx context.Context, req *Req) (*Resp, error) {
ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
defer cancel()

dbCtx, dbCancel := context.WithTimeout(ctx, 2*time.Second)
defer dbCancel()

user, err := s.repo.Get(dbCtx, req.ID)
if err != nil {
return nil, fmt.Errorf("get user: %w", err)
}

rpcCtx, rpcCancel := context.WithTimeout(ctx, 3*time.Second)
defer rpcCancel()

return s.rpc.Call(rpcCtx, user)
}
//Context 超时逐层收敛（Timeout Convergence）