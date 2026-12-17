class Solution {
    public int longestArithmetic(int[] nums) {
        int n = nums.length;
        int[] L = new int[n], R = new int[n];
        Arrays.fill(L, 1); Arrays.fill(R, 1);
        for (int i = 1; i < n; i++)                                  // Step 1: run ending at i
            L[i] = (i >= 2 && nums[i] - nums[i-1] == nums[i-1] - nums[i-2]) ? L[i-1] + 1 : 2;
        for (int i = n - 2; i >= 0; i--)                             // Step 2: run starting at i
            R[i] = (i <= n - 3 && nums[i+1] - nums[i] == nums[i+2] - nums[i+1]) ? R[i+1] + 1 : 2;
        int best = 0;
        for (int x : L) best = Math.max(best, x);                    // Step 3: no change
        for (int i = 0; i < n; i++) {                                // Step 4: change nums[i]
            if (i >= 1) best = Math.max(best, L[i-1] + 1);           // extend the left run
            if (i <= n - 2) best = Math.max(best, R[i+1] + 1);       // extend the right run
            if (i >= 1 && i <= n - 2 && (nums[i+1] - nums[i-1]) % 2 == 0) {
                int d = (nums[i+1] - nums[i-1]) / 2;                 // the middle value fits
                int left = (i >= 2 && nums[i-1] - nums[i-2] == d) ? L[i-1] : 1;
                int right = (i <= n - 3 && nums[i+2] - nums[i+1] == d) ? R[i+1] : 1;
                best = Math.max(best, left + 1 + right);             // join both runs
            }
        }
        return Math.min(best, n);                                    // Step 5
    }
}
