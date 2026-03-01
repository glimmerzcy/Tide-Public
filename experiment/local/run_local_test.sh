. ./local_cli.sh

. ./build.sh

# run_sim_test hotstuff 16 4 400 128 0 40000 60
# run_multi_process_test
run_multi_process_test hotstuff 16 4 400 128 0 40000 60
run_multi_process_test crackle 16 4 400 128 0 40000 60
run_multi_process_test kauri 16 4 400 128 0 40000 60
run_multi_process_test tide 16 4 400 128 0 40000 60
