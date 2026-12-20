class Solution {
    public long subArrayRanges(int[] nums) {
        int n = nums.length;
        Deque<Integer> highs = new ArrayDeque<>();
        Deque<Integer> lows = new ArrayDeque<>();
        long ans = 0;

        for (int r = 0; r <= n; r++) {
            while (!highs.isEmpty() && (r == n || nums[highs.peek()] <= nums[r])) {
                int i = highs.pop();
                int left = highs.isEmpty() ? -1 : highs.peek();
                ans += (long) nums[i] * (i - left) * (r - i);
            }

            while (!lows.isEmpty() && (r == n || nums[lows.peek()] >= nums[r])) {
                int i = lows.pop();
                int left = lows.isEmpty() ? -1 : lows.peek();
                ans -= (long) nums[i] * (i - left) * (r - i);
            }

            if (r < n) {
                highs.push(r);
                lows.push(r);
            }
        }
        return ans;
    }
}
